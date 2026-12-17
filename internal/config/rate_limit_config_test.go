package config_test

import (
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	"github.com/auth0/terraform-provider-auth0/internal/provider"
	"github.com/auth0/terraform-provider-auth0/internal/ratelimit"
)

func TestParseResourceConfigDataRateLimit(t *testing.T) {
	credentials := map[string]interface{}{
		"domain":    "example.auth0.com",
		"api_token": "token",
	}
	withRateLimit := func(block map[string]interface{}) map[string]interface{} {
		raw := map[string]interface{}{"rate_limit": []interface{}{block}}
		for k, v := range credentials {
			raw[k] = v
		}
		return raw
	}

	var testCases = []struct {
		name     string
		raw      map[string]interface{}
		env      map[string]string
		expected ratelimit.Config
		errorMsg string
	}{
		{
			name:     "pacing is off when nothing is set",
			raw:      credentials,
			expected: ratelimit.Config{},
		},
		{
			name:     "block with rate and burst",
			raw:      withRateLimit(map[string]interface{}{"requests_per_second": 2.0, "burst": 10}),
			expected: ratelimit.Config{RequestsPerSecond: 2, Burst: 10, MaxWait: 10 * time.Minute},
		},
		{
			name:     "block with a fractional rate: burst defaults to the rate rounded up",
			raw:      withRateLimit(map[string]interface{}{"requests_per_second": 0.5, "max_wait": "30s"}),
			expected: ratelimit.Config{RequestsPerSecond: 0.5, Burst: 1, MaxWait: 30 * time.Second},
		},
		{
			name: "environment variables when the block is not set",
			raw:  credentials,
			env: map[string]string{
				"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "16",
				"AUTH0_RATE_LIMIT_BURST":               "50",
				"AUTH0_RATE_LIMIT_MAX_WAIT":            "5m",
			},
			expected: ratelimit.Config{RequestsPerSecond: 16, Burst: 50, MaxWait: 5 * time.Minute},
		},
		{
			name:     "the block wins over environment variables",
			raw:      withRateLimit(map[string]interface{}{"requests_per_second": 2.0}),
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "16", "AUTH0_RATE_LIMIT_BURST": "50"},
			expected: ratelimit.Config{RequestsPerSecond: 2, Burst: 2, MaxWait: 10 * time.Minute},
		},
		{
			name:     "invalid rate in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "fast"},
			errorMsg: `AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND = "fast": must be a number from 0.01 to 100000.`,
		},
		{
			name:     "NaN rate in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "NaN"},
			errorMsg: `AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND = "NaN": must be a number from 0.01 to 100000.`,
		},
		{
			name:     "infinite rate in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "Inf"},
			errorMsg: `AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND = "Inf": must be a number from 0.01 to 100000.`,
		},
		{
			name:     "rate below the minimum in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "0.001"},
			errorMsg: `AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND = "0.001": must be a number from 0.01 to 100000.`,
		},
		{
			name:     "burst without a rate in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_BURST": "10"},
			errorMsg: `AUTH0_RATE_LIMIT_BURST = "10": needs AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND too, or pacing stays off.`,
		},
		{
			name:     "max wait without a rate in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_MAX_WAIT": "5m"},
			errorMsg: `AUTH0_RATE_LIMIT_MAX_WAIT = "5m": needs AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND too, or pacing stays off.`,
		},
		{
			name:     "invalid burst in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "2", "AUTH0_RATE_LIMIT_BURST": "0"},
			errorMsg: `AUTH0_RATE_LIMIT_BURST = "0": must be a whole number from 1 to 100000.`,
		},
		{
			name:     "burst above the maximum in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "2", "AUTH0_RATE_LIMIT_BURST": "200000"},
			errorMsg: `AUTH0_RATE_LIMIT_BURST = "200000": must be a whole number from 1 to 100000.`,
		},
		{
			name:     "invalid max wait in the environment",
			raw:      credentials,
			env:      map[string]string{"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND": "2", "AUTH0_RATE_LIMIT_MAX_WAIT": "-1s"},
			errorMsg: `AUTH0_RATE_LIMIT_MAX_WAIT = "-1s": must be a duration greater than zero, such as 30s or 10m.`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, name := range []string{
				"AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND", "AUTH0_RATE_LIMIT_BURST", "AUTH0_RATE_LIMIT_MAX_WAIT",
			} {
				t.Setenv(name, testCase.env[name])
			}

			data := schema.TestResourceDataRaw(t, provider.New().Schema, testCase.raw)
			cfg, diags := config.ParseResourceConfigData(data)

			if testCase.errorMsg != "" {
				require.Len(t, diags, 1)
				assert.Equal(t, "Invalid rate limit configuration", diags[0].Summary)
				assert.Equal(t, testCase.errorMsg, diags[0].Detail)
				return
			}

			require.Empty(t, diags)
			assert.Equal(t, testCase.expected, cfg.RateLimit)
		})
	}
}

func TestRateLimitSchemaValidation(t *testing.T) {
	rateLimit := provider.New().Schema["rate_limit"].Elem.(*schema.Resource).Schema

	_, errs := rateLimit["requests_per_second"].ValidateFunc(0.0, "requests_per_second")
	assert.NotEmpty(t, errs, "a rate of 0 is rejected")

	_, errs = rateLimit["requests_per_second"].ValidateFunc(200000.0, "requests_per_second")
	assert.NotEmpty(t, errs, "a rate above the maximum is rejected")

	_, errs = rateLimit["burst"].ValidateFunc(0, "burst")
	assert.NotEmpty(t, errs, "a burst of 0 is rejected")

	_, errs = rateLimit["burst"].ValidateFunc(200000, "burst")
	assert.NotEmpty(t, errs, "a burst above the maximum is rejected")

	_, errs = rateLimit["max_wait"].ValidateFunc("soon", "max_wait")
	assert.NotEmpty(t, errs, "max_wait must be a duration")

	_, errs = rateLimit["max_wait"].ValidateFunc("90s", "max_wait")
	assert.Empty(t, errs)
}
