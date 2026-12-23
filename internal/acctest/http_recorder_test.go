package acctest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/dnaeon/go-vcr.v3/cassette"
)

func TestReplaceTenantName(t *testing.T) {
	const tenant = "config"

	testCases := []struct {
		name     string
		text     string
		expected string
	}{
		{
			name:     "replaces the tenant in a JSON string",
			text:     `{"tenant":"config"}`,
			expected: `{"tenant":"` + recordingsTenant + `"}`,
		},
		{
			name:     "replaces the tenant in a host name",
			text:     `https://config.eu.auth0.com/.well-known/jwks.json`,
			expected: `https://` + recordingsTenant + `.eu.auth0.com/.well-known/jwks.json`,
		},
		{
			name:     "replaces the tenant next to a hyphen or a slash",
			text:     `config-cd, /config/, config`,
			expected: recordingsTenant + `-cd, /` + recordingsTenant + `/, ` + recordingsTenant,
		},
		{
			name:     "keeps an identifier that contains the tenant",
			text:     `{"jwt_configuration":{"alg":"RS256"}}`,
			expected: `{"jwt_configuration":{"alg":"RS256"}}`,
		},
		{
			name:     "keeps an identifier that starts with the tenant",
			text:     `configuration, config2, config_name`,
			expected: `configuration, config2, config_name`,
		},
		{
			name:     "keeps an identifier that joins the tenant with an underscore",
			text:     `default_config, _config`,
			expected: `default_config, _config`,
		},
		{
			name:     "replaces the tenant after an escape or an encoded character",
			text:     `line\nconfig and https:%252F%252Fconfig.eu.auth0.com and \u002fconfig`,
			expected: `line\n` + recordingsTenant + ` and https:%252F%252F` + recordingsTenant + `.eu.auth0.com and \u002f` + recordingsTenant,
		},
		{
			name:     "replaces only the standalone matches in a mixed text",
			text:     `{"tenant":"config","jwt_configuration":{},"issuer":"https://config.eu.auth0.com/"}`,
			expected: `{"tenant":"` + recordingsTenant + `","jwt_configuration":{},"issuer":"https://` + recordingsTenant + `.eu.auth0.com/"}`,
		},
		{
			name:     "returns text without the tenant as it is",
			text:     `{"name":"My client"}`,
			expected: `{"name":"My client"}`,
		},
		{
			name:     "returns an empty text as it is",
			text:     ``,
			expected: ``,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, replaceTenantName(testCase.text, tenant, recordingsTenant))
		})
	}

	t.Run("returns the text as it is when the tenant is empty", func(t *testing.T) {
		assert.Equal(t, "config", replaceTenantName("config", "", recordingsTenant))
	})
}

// TestReplaceTenantNameMatchesReplaceAll proves that the new logic gives the same result as the previous
// plain replace, as long as the tenant is not part of an identifier. Recordings of such texts stay the same.
func TestReplaceTenantNameMatchesReplaceAll(t *testing.T) {
	texts := []string{
		`{"tenant":"my-tenant","issuer":"https://my-tenant.eu.auth0.com/"}`,
		`{"callbacks":["https://my-tenant.eu.auth0.com/callback"]}`,
		`my-tenant my-tenant-cd my-tenant.us.auth0.com`,
		`https:%252F%252Fmy-tenant.eu.auth0.com%252Fapi line\nmy-tenant \u002fmy-tenant`,
		`{"name":"no tenant name here"}`,
	}

	for _, text := range texts {
		assert.Equal(t, strings.ReplaceAll(text, "my-tenant", recordingsTenant), replaceTenantName(text, "my-tenant", recordingsTenant), text)
	}
}

func TestRedactDomain(t *testing.T) {
	const domain = "config.test-env.auth0c.com"

	interaction := &cassette.Interaction{
		Request: cassette.Request{
			Host: domain,
			URL:  "https://" + domain + "/api/v2/clients",
			Body: `{"name":"client","jwt_configuration":{"alg":"RS256"}}`,
		},
		Response: cassette.Response{
			Body: `{"tenant":"config","jwt_configuration":{"alg":"RS256","lifetime_in_seconds":36000}}`,
		},
	}

	redactDomain(interaction, domain)

	assert.Equal(t, RecordingsDomain, interaction.Request.Host)
	assert.Equal(t, "https://"+RecordingsDomain+"/api/v2/clients", interaction.Request.URL)
	assert.Equal(t, `{"name":"client","jwt_configuration":{"alg":"RS256"}}`, interaction.Request.Body)
	assert.Equal(t,
		`{"tenant":"`+recordingsTenant+`","jwt_configuration":{"alg":"RS256","lifetime_in_seconds":36000}}`,
		interaction.Response.Body,
	)
}

func TestRedactSensitiveDataInMetricStream(t *testing.T) {
	const domain = "tenant.test-env.auth0c.com"

	t.Run("redacts the key in a create request", func(t *testing.T) {
		interaction := &cassette.Interaction{
			Request: cassette.Request{
				Method: http.MethodPost,
				URL:    "https://" + domain + "/api/v2/metric-streams",
				Body: `{"name":"stream","destination":{"type":"otlp",` +
					`"configuration":{"endpoint":"https://otlp.example.com","api_key":"super-secret"}}}`,
			},
		}

		redactSensitiveDataInMetricStream(t, interaction, domain)

		assert.NotContains(t, interaction.Request.Body, "super-secret")
		assert.JSONEq(t,
			`{"name":"stream","destination":{"type":"otlp",`+
				`"configuration":{"endpoint":"https://otlp.example.com","api_key":"[REDACTED]"}}}`,
			interaction.Request.Body,
		)
	})

	t.Run("redacts the key in an update request", func(t *testing.T) {
		interaction := &cassette.Interaction{
			Request: cassette.Request{
				Method: http.MethodPatch,
				URL:    "https://" + domain + "/api/v2/metric-streams/est_aaaaaaaaaaaaaaaaaaaaaa",
				Body:   `{"destination":{"type":"datadog","configuration":{"site":"datadoghq.com","api_key":"super-secret"}}}`,
			},
		}

		redactSensitiveDataInMetricStream(t, interaction, domain)

		assert.NotContains(t, interaction.Request.Body, "super-secret")
	})

	t.Run("keeps other requests unchanged", func(t *testing.T) {
		body := `{"name":"client","api_key":"keep"}`
		interaction := &cassette.Interaction{
			Request: cassette.Request{
				Method: http.MethodPost,
				URL:    "https://" + domain + "/api/v2/clients",
				Body:   body,
			},
		}

		redactSensitiveDataInMetricStream(t, interaction, domain)

		assert.Equal(t, body, interaction.Request.Body)
	})

	t.Run("keeps a request without a body unchanged", func(t *testing.T) {
		interaction := &cassette.Interaction{
			Request: cassette.Request{
				Method: http.MethodGet,
				URL:    "https://" + domain + "/api/v2/metric-streams?take=1",
			},
		}

		redactSensitiveDataInMetricStream(t, interaction, domain)

		assert.Empty(t, interaction.Request.Body)
	})
}

func TestRedactSensitiveDataInClient_RotateSecret(t *testing.T) {
	const domain = "tenant.test-env.auth0c.com"

	const rotateResponse = `{"client_id":"abc123","client_secret":"super-secret",` +
		`"signing_keys":[{"cert":"real-cert"}]}`

	t.Run("redacts the secret and signing key in a rotate-secret response", func(t *testing.T) {
		interaction := &cassette.Interaction{
			Request: cassette.Request{
				Method: http.MethodPost,
				URL:    "https://" + domain + "/api/v2/clients/abc123/rotate-secret",
			},
			Response: cassette.Response{Code: http.StatusOK, Body: rotateResponse},
		}

		redactSensitiveDataInClient(t, interaction, domain)

		assert.NotContains(t, interaction.Response.Body, "super-secret")
		assert.NotContains(t, interaction.Response.Body, "real-cert")
		assert.Contains(t, interaction.Response.Body, `"client_secret":"[REDACTED]"`)
	})

	t.Run("leaves other POST requests under a client unchanged", func(t *testing.T) {
		interaction := &cassette.Interaction{
			Request: cassette.Request{
				Method: http.MethodPost,
				URL:    "https://" + domain + "/api/v2/clients/abc123/credentials",
			},
			Response: cassette.Response{Code: http.StatusCreated, Body: rotateResponse},
		}

		redactSensitiveDataInClient(t, interaction, domain)

		require.Equal(t, rotateResponse, interaction.Response.Body)
	})
}
