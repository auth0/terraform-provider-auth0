package config

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/rehttp"
	"github.com/auth0/go-auth0"
	"github.com/auth0/go-auth0/management"
	managementv3 "github.com/auth0/go-auth0/v3/management/client"
	"github.com/auth0/go-auth0/v3/management/option"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/meta"
	"github.com/zalando/go-keyring"

	"github.com/auth0/terraform-provider-auth0/internal/mutex"
	"github.com/auth0/terraform-provider-auth0/internal/ratelimit"
)

const providerName = "Terraform-Provider-Auth0"    // #nosec G101
const secretAccessToken = "Auth0 CLI Access Token" // #nosec G101

// Access tokens have no size limit, but should be smaller than (50*2048) bytes.
// The max number of loops safeguards against infinite loops, however unlikely.
const secretAccessTokenMaxChunks = 50

var version = "dev"

// cliConfigPath is the default path to the auth0-cli config file.
var cliConfigPath = path.Join(os.Getenv("HOME"), ".config", "auth0", "config.json")

// SetCliConfigPath sets the path to the auth0-cli config file.
func SetCliConfigPath(p string) {
	cliConfigPath = p
}

// CliConfig holds CLI configuration settings.
type CliConfig struct {
	Tenants map[string]struct {
		AccessToken string    `json:"access_token,omitempty"`
		ExpiresAt   time.Time `json:"expires_at"`
	} `json:"tenants"`
}

// Config is the type used for the
// *schema.Provider meta parameter.
type Config struct {
	api   *management.Management
	apiv3 *managementv3.Management
	mutex *mutex.KeyValue
}

// New instantiates a new Config.
func New(apiClient *management.Management) *Config {
	return &Config{
		api:   apiClient,
		mutex: mutex.New(),
	}
}

// NewWithV3 instantiates a new Config with both v1 and v3 clients.
func NewWithV3(apiClient *management.Management, apiClientV3 *managementv3.Management) *Config {
	return &Config{
		api:   apiClient,
		apiv3: apiClientV3,
		mutex: mutex.New(),
	}
}

// GetAPI fetches an instance of the *management.Management client.
func (c *Config) GetAPI() *management.Management {
	return c.api
}

// GetAPIV3 fetches an instance of the v3 *managementv3.Management client.
func (c *Config) GetAPIV3() *managementv3.Management {
	return c.apiv3
}

// GetMutex fetches an instance of the *mutex.KeyValue.
func (c *Config) GetMutex() *mutex.KeyValue {
	return c.mutex
}

// ProviderConfig holds the loaded provider configuration values.
type ProviderConfig struct {
	Debug                     bool
	Domain                    string
	ClientID                  string
	ClientSecret              string
	APIToken                  string
	Audience                  string
	ClientAssertionPrivateKey string
	ClientAssertionSigningAlg string
	CustomDomainHeader        string
	RateLimit                 ratelimit.Config
}

// ParseResourceConfigData parses the *schema.ResourceData.
func ParseResourceConfigData(data *schema.ResourceData) (ProviderConfig, diag.Diagnostics) {
	cfg := ProviderConfig{
		Domain:                    data.Get("domain").(string),
		Debug:                     data.Get("debug").(bool),
		ClientID:                  data.Get("client_id").(string),
		ClientSecret:              data.Get("client_secret").(string),
		APIToken:                  data.Get("api_token").(string),
		Audience:                  data.Get("audience").(string),
		ClientAssertionPrivateKey: data.Get("client_assertion_private_key").(string),
		ClientAssertionSigningAlg: data.Get("client_assertion_signing_alg").(string),
		CustomDomainHeader:        data.Get("custom_domain_header").(string),
	}

	rateLimit, d := parseRateLimit(data)
	if d != nil {
		return ProviderConfig{}, d
	}
	cfg.RateLimit = rateLimit

	dynamicCredentials := data.Get("dynamic_credentials").(bool)
	cliLogin := data.Get("cli_login").(bool)

	// Helper to return missing domain diagnostic.
	missingDomain := func(vars string) diag.Diagnostics {
		return diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "Missing required configuration",
			Detail:   fmt.Sprintf("The 'AUTH0_DOMAIN' must be specified along with %s.", vars),
		}}
	}

	switch {
	case dynamicCredentials:
		if cfg.Domain == "" {
			return ProviderConfig{}, missingDomain("'AUTH0_DYNAMIC_CREDENTIALS'")
		}

	case cliLogin:
		if cfg.Domain == "" {
			return ProviderConfig{}, missingDomain("'AUTH0_CLI_LOGIN'")
		}

		// Fetch and validate CLI token.
		tempToken, diags := fetchAndValidateCLIToken(cfg.Domain)
		if diags != nil {
			return ProviderConfig{}, diags
		}

		// Set the apiToken to the valid tempToken.
		cfg.APIToken = tempToken

	case cfg.APIToken != "":
		if cfg.Domain == "" {
			return ProviderConfig{}, missingDomain("'AUTH0_API_TOKEN'")
		}

	case cfg.ClientID != "":
		var (
			hasSecret    = cfg.ClientSecret != ""
			hasAssertion = cfg.ClientAssertionPrivateKey != "" && cfg.ClientAssertionSigningAlg != ""
		)

		if !hasSecret && !hasAssertion {
			return ProviderConfig{}, diag.Diagnostics{{
				Severity: diag.Error,
				Summary:  "Missing required configuration",
				Detail: "When 'AUTH0_CLIENT_ID' is provided, either 'AUTH0_CLIENT_SECRET' or both " +
					"'AUTH0_CLIENT_ASSERTION_PRIVATE_KEY' and 'AUTH0_CLIENT_ASSERTION_SIGNING_ALG' must also be specified.",
			}}
		}

		if cfg.Domain == "" {
			switch {
			case hasSecret:
				return ProviderConfig{}, missingDomain("'AUTH0_CLIENT_ID' and 'AUTH0_CLIENT_SECRET'")
			case hasAssertion:
				return ProviderConfig{}, missingDomain("'AUTH0_CLIENT_ID', 'AUTH0_CLIENT_ASSERTION_PRIVATE_KEY', and 'AUTH0_CLIENT_ASSERTION_SIGNING_ALG'")
			}
		}

	default:
		return ProviderConfig{}, diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "Missing environment variables",
			Detail: "AUTH0_DOMAIN is required. Then, configure either AUTH0_API_TOKEN, " +
				"or AUTH0_CLIENT_ID and AUTH0_CLIENT_SECRET, " +
				"or AUTH0_CLIENT_ID, AUTH0_CLIENT_ASSERTION_PRIVATE_KEY, and AUTH0_CLIENT_ASSERTION_SIGNING_ALG, " +
				"or enable CLI login with AUTH0_CLI_LOGIN=true.",
		}}
	}

	return cfg, nil
}

// Env vars for pacing, used when the rate_limit block isn't set.
const (
	envRateLimitRequestsPerSecond = "AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND"
	envRateLimitBurst             = "AUTH0_RATE_LIMIT_BURST"
	envRateLimitMaxWait           = "AUTH0_RATE_LIMIT_MAX_WAIT"
)

// parseRateLimit reads the rate_limit block, or the AUTH0_RATE_LIMIT_* env vars
// when the block isn't set. With neither, pacing is off.
func parseRateLimit(data *schema.ResourceData) (ratelimit.Config, diag.Diagnostics) {
	if blocks, ok := data.Get("rate_limit").([]interface{}); ok && len(blocks) > 0 && blocks[0] != nil {
		block := blocks[0].(map[string]interface{})
		cfg := ratelimit.Config{
			RequestsPerSecond: block["requests_per_second"].(float64),
			Burst:             block["burst"].(int),
		}
		if v, _ := block["max_wait"].(string); v != "" {
			d, err := time.ParseDuration(v)
			if err != nil {
				return ratelimit.Config{}, rateLimitError("rate_limit.max_wait", v, err)
			}
			cfg.MaxWait = d
		}
		return cfg.Normalized(), nil
	}

	rps := os.Getenv(envRateLimitRequestsPerSecond)
	if rps == "" {
		for _, name := range []string{envRateLimitBurst, envRateLimitMaxWait} {
			if v := os.Getenv(name); v != "" {
				return ratelimit.Config{}, rateLimitError(name, v,
					fmt.Errorf("needs %s too, or pacing stays off", envRateLimitRequestsPerSecond))
			}
		}
		return ratelimit.Config{}, nil
	}

	var cfg ratelimit.Config
	v, err := strconv.ParseFloat(rps, 64)
	if err != nil || math.IsNaN(v) || v < ratelimit.MinRequestsPerSecond || v > ratelimit.MaxRequestsPerSecond {
		return ratelimit.Config{}, rateLimitError(envRateLimitRequestsPerSecond, rps,
			fmt.Errorf("must be a number from %g to %g", ratelimit.MinRequestsPerSecond, float64(ratelimit.MaxRequestsPerSecond)))
	}
	cfg.RequestsPerSecond = v

	if burst := os.Getenv(envRateLimitBurst); burst != "" {
		b, err := strconv.Atoi(burst)
		if err != nil || b < 1 || b > ratelimit.MaxBurst {
			return ratelimit.Config{}, rateLimitError(envRateLimitBurst, burst, fmt.Errorf("must be a whole number from 1 to %d", ratelimit.MaxBurst))
		}
		cfg.Burst = b
	}

	if maxWait := os.Getenv(envRateLimitMaxWait); maxWait != "" {
		d, err := time.ParseDuration(maxWait)
		if err != nil || d <= 0 {
			return ratelimit.Config{}, rateLimitError(envRateLimitMaxWait, maxWait, fmt.Errorf("must be a duration greater than zero, such as 30s or 10m"))
		}
		cfg.MaxWait = d
	}

	return cfg.Normalized(), nil
}

func rateLimitError(setting, value string, err error) diag.Diagnostics {
	return diag.Diagnostics{{
		Severity: diag.Error,
		Summary:  "Invalid rate limit configuration",
		Detail:   fmt.Sprintf("%s = %q: %s.", setting, value, strings.TrimSuffix(err.Error(), ".")),
	}}
}

// ConfigureProvider will configure the *schema.Provider so that
// *management.Management client and *mutex.KeyValue is stored
// and passed into the subsequent resources as the meta parameter.
func ConfigureProvider(terraformVersion *string) schema.ConfigureContextFunc {
	return func(ctx context.Context, data *schema.ResourceData) (interface{}, diag.Diagnostics) {
		config, d := ParseResourceConfigData(data)
		if d != nil {
			return nil, d
		}

		if config.RateLimit.Enabled() {
			tflog.Info(ctx, "Pacing Auth0 Management API requests", map[string]interface{}{
				"requests_per_second": config.RateLimit.RequestsPerSecond,
				"burst":               config.RateLimit.Burst,
				"max_wait":            config.RateLimit.MaxWait.String(),
			})
		}

		// One HTTP client for both SDK clients, so they share one rate-limit budget.
		httpClient := customClientWithRetries(config.RateLimit)

		apiClient, err := management.New(config.Domain,
			authenticationOption(config),
			management.WithUserAgent(userAgent(terraformVersion)),
			management.WithAuth0ClientEnvEntry(providerName, version),
			management.WithNoRetries(),
			management.WithClient(httpClient),
			management.WithCustomDomainHeader(config.CustomDomainHeader),
			management.WithDebug(config.Debug))

		if err != nil {
			return nil, diag.FromErr(err)
		}

		apiClientV3, err := newManagementV3(config, terraformVersion, httpClient)
		if err != nil {
			return nil, diag.FromErr(err)
		}

		return NewWithV3(apiClient, apiClientV3), nil
	}
}

// newManagementV3 builds the v3 management client. The SDK's own retries are
// disabled, as they are for the v1 client, because httpClient already handles
// retries; leaving both enabled would retry every failed request at two levels.
func newManagementV3(config ProviderConfig, terraformVersion *string, httpClient *http.Client) (*managementv3.Management, error) {
	return managementv3.New(config.Domain,
		authenticationOptionV3(config),
		option.WithUserAgent(userAgent(terraformVersion)),
		option.WithAuth0ClientEnvEntry(providerName, version),
		option.WithoutRetries(),
		option.WithHTTPClient(httpClient),
		option.WithCustomDomainHeader(config.CustomDomainHeader),
		option.WithDebug(config.Debug))
}

func fetchAndValidateCLIToken(domain string) (string, diag.Diagnostics) {
	var tempToken string
	for i := 0; i < secretAccessTokenMaxChunks; i++ {
		chunk, err := keyring.Get(fmt.Sprintf("%s %d", secretAccessToken, i), domain)
		if errors.Is(err, keyring.ErrNotFound) || err != nil {
			break
		}
		tempToken += chunk
	}

	// If no token was found, try to fetch token from CLI config file.
	if tempToken == "" {
		configToken, err := getAccessTokenFromCliConfigFile(domain)
		if err != nil {
			return "", diag.Diagnostics{{
				Severity: diag.Error,
				Summary:  "Failed to read config.json file",
				Detail:   err.Error(),
			}}
		}

		tempToken = configToken
	}

	// If no token was found, error out.
	if tempToken == "" {
		return "", diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "Authentication required",
			Detail:   "No CLI token found. Please log in using 'auth0 login' via auth0-cli or disable 'AUTH0_CLI_LOGIN'.",
		}}
	}

	// Check if the token is expired.
	if err := validateTokenExpiry(tempToken); err != nil {
		return "", diag.Diagnostics{{
			Severity: diag.Error,
			Summary:  "Token validation failed",
			Detail:   err.Error(),
		}}
	}

	return tempToken, nil
}

func decodeSegment(seg string) ([]byte, error) {
	// Add padding if necessary.
	if l := len(seg) % 4; l > 0 {
		seg += strings.Repeat("=", 4-l)
	}
	return base64.URLEncoding.DecodeString(seg)
}

func decodeJWT(token string) (map[string]interface{}, map[string]interface{}, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, nil, fmt.Errorf("invalid JWT format")
	}

	headerBytes, err := decodeSegment(parts[0])
	if err != nil {
		return nil, nil, fmt.Errorf("error decoding header: %w", err)
	}
	payloadBytes, err := decodeSegment(parts[1])
	if err != nil {
		return nil, nil, fmt.Errorf("error decoding payload: %w", err)
	}

	var header, payload map[string]interface{}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, nil, fmt.Errorf("error unmarshalling header: %w", err)
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, nil, fmt.Errorf("error unmarshalling payload: %w", err)
	}

	return header, payload, nil
}

func validateTokenExpiry(tokenString string) error {
	_, payload, err := decodeJWT(tokenString)
	if err != nil {
		return err
	}

	if exp, ok := payload["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return fmt.Errorf("expired token: the stored auth0-cli token has expired. Please log in again")
		}
	} else {
		return fmt.Errorf("missing expiration: the token does not contain an expiration claim")
	}

	return nil
}

// userAgent computes the desired User-Agent header for the *management.Management client.
func userAgent(terraformVersion *string) string {
	sdkVersion := auth0.Version
	terraformSDKVersion := meta.SDKVersionString() //nolint:staticcheck

	userAgent := fmt.Sprintf(
		"%s/%s (Go-Auth0-SDK/%s; Terraform-SDK/%s; Terraform/%s)",
		providerName,
		version,
		sdkVersion,
		terraformSDKVersion,
		*terraformVersion,
	)

	return userAgent
}

// authenticationOption computes the desired authentication option for the *management.Management client.
func authenticationOption(cfg ProviderConfig) management.Option {
	ctx := context.Background()

	switch {
	case cfg.APIToken != "":
		return management.WithStaticToken(cfg.APIToken)
	case cfg.Audience != "":
		if cfg.ClientAssertionPrivateKey != "" {
			return management.WithClientCredentialsPrivateKeyJwtAndAudience(
				ctx,
				cfg.ClientID,
				cfg.ClientAssertionPrivateKey,
				cfg.ClientAssertionSigningAlg,
				cfg.Audience,
			)
		}
		return management.WithClientCredentialsAndAudience(
			ctx,
			cfg.ClientID,
			cfg.ClientSecret,
			cfg.Audience,
		)
	case cfg.ClientAssertionPrivateKey != "":
		return management.WithClientCredentialsPrivateKeyJwt(
			ctx,
			cfg.ClientID,
			cfg.ClientAssertionPrivateKey,
			cfg.ClientAssertionSigningAlg,
		)

	default:
		return management.WithClientCredentials(ctx, cfg.ClientID, cfg.ClientSecret)
	}
}

// authenticationOptionV3 computes the desired authentication option for the v3 management client.
func authenticationOptionV3(cfg ProviderConfig) option.RequestOption {
	ctx := context.Background()

	switch {
	case cfg.APIToken != "":
		return option.WithToken(cfg.APIToken)
	case cfg.Audience != "":
		if cfg.ClientAssertionPrivateKey != "" {
			return option.WithClientCredentialsPrivateKeyJwtAndAudience(
				ctx,
				cfg.ClientID,
				cfg.ClientAssertionPrivateKey,
				cfg.ClientAssertionSigningAlg,
				cfg.Audience,
			)
		}
		return option.WithClientCredentialsAndAudience(
			ctx,
			cfg.ClientID,
			cfg.ClientSecret,
			cfg.Audience,
		)
	case cfg.ClientAssertionPrivateKey != "":
		return option.WithClientCredentialsPrivateKeyJwt(
			ctx,
			cfg.ClientID,
			cfg.ClientAssertionPrivateKey,
			cfg.ClientAssertionSigningAlg,
		)

	default:
		return option.WithClientCredentials(ctx, cfg.ClientID, cfg.ClientSecret)
	}
}

// rateLimitMetrics tracks API usage and rate limit encounters throughout execution.
type rateLimitMetrics struct {
	mu                sync.Mutex
	totalRequests     int
	rateLimitHits     int
	totalWaitDuration time.Duration
	minRemaining      int
	maxRemaining      int
	firstRequest      time.Time
	lastRequest       time.Time
}

// Global metrics instance (per provider configuration).
var globalMetrics = &rateLimitMetrics{
	minRemaining: -1, // -1 means not yet set.
}

func (m *rateLimitMetrics) recordRequest(remaining int, wasRateLimited bool, waitDuration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if m.totalRequests == 0 {
		m.firstRequest = now
	}
	m.lastRequest = now

	m.totalRequests++

	if wasRateLimited {
		m.rateLimitHits++
		m.totalWaitDuration += waitDuration
	}

	// Track min/max remaining.
	if remaining >= 0 {
		if m.minRemaining == -1 || remaining < m.minRemaining {
			m.minRemaining = remaining
		}
		if remaining > m.maxRemaining {
			m.maxRemaining = remaining
		}
	}
}

func (m *rateLimitMetrics) logSummary(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.totalRequests == 0 {
		return
	}

	efficiencyScore := 100.0
	if m.totalRequests > 0 {
		efficiencyScore = 100.0 - (float64(m.rateLimitHits)/float64(m.totalRequests))*100.0
	}

	tflog.Info(ctx, "Auth0 API Usage Summary",
		map[string]interface{}{
			"total_requests":      m.totalRequests,
			"rate_limit_hits":     m.rateLimitHits,
			"total_wait_duration": m.totalWaitDuration.String(),
			"min_remaining":       m.minRemaining,
			"max_remaining":       m.maxRemaining,
			"efficiency_score":    fmt.Sprintf("%.1f%%", efficiencyScore),
			"execution_duration":  m.lastRequest.Sub(m.firstRequest).String(),
		},
	)
}

// rateLimitLoggingTransport wraps an http.RoundTripper to provide diagnostic
// logging and metrics tracking for rate limits.
type rateLimitLoggingTransport struct {
	transport http.RoundTripper
	metrics   *rateLimitMetrics
}

func (t *rateLimitLoggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	resp, err := t.transport.RoundTrip(req)
	if err != nil {
		return resp, err
	}

	// Extract rate limit headers.
	remaining := resp.Header.Get("X-RateLimit-Remaining")
	limit := resp.Header.Get("X-RateLimit-Limit")
	resetAt := resp.Header.Get("X-RateLimit-Reset")

	// Parse remaining for metrics.
	remainingInt := -1
	if remaining != "" {
		remainingInt, _ = strconv.Atoi(remaining)
	}

	wasRateLimited := resp.StatusCode == http.StatusTooManyRequests
	var waitDuration time.Duration

	if wasRateLimited {
		resetAtUnix, _ := strconv.ParseInt(resetAt, 10, 64)
		resetTime := time.Unix(resetAtUnix, 0)
		waitDuration = time.Until(resetTime)

		// Log rate limit encounter with details.
		tflog.Warn(ctx, "Auth0 rate limit exceeded, waiting for reset",
			map[string]interface{}{
				"rate_limit":            limit,
				"rate_limit_remaining":  remaining,
				"rate_limit_reset_at":   resetTime.Format(time.RFC3339),
				"wait_duration":         waitDuration.String(),
				"wait_duration_seconds": int(waitDuration.Seconds()),
			},
		)

		tflog.Info(ctx,
			"The provider will automatically retry after the rate limit resets. "+
				"To reduce rate limit consumption in the future, consider: "+
				"(1) Using fetch_* parameters (fetch_roles, fetch_permissions, etc.) to disable unnecessary API calls, "+
				"(2) Reducing the number of data source lookups, "+
				"(3) Using 'terraform plan -target' for specific resources.",
		)
	}

	if t.metrics != nil {
		t.metrics.recordRequest(remainingInt, wasRateLimited, waitDuration)
	}

	if wasRateLimited {
		return resp, err
	}

	// Provide proximity warnings before hitting rate limits.
	if remaining != "" && limit != "" {
		remainingInt, errRemaining := strconv.Atoi(remaining)
		limitInt, errLimit := strconv.Atoi(limit)

		if errRemaining == nil && errLimit == nil && limitInt > 0 {
			percentRemaining := float64(remainingInt) / float64(limitInt) * 100

			switch {
			case percentRemaining <= 5 && percentRemaining > 0:
				tflog.Error(ctx, "Critical: Very close to rate limit",
					map[string]interface{}{
						"rate_limit_remaining": remaining,
						"rate_limit_total":     limit,
						"percent_remaining":    fmt.Sprintf("%.1f%%", percentRemaining),
					},
				)
				tflog.Info(ctx,
					"Less than 5% of rate limit remaining. "+
						"Execution may be significantly delayed if rate limit is exceeded. "+
						"Strongly recommend: Set fetch_roles=false and fetch_permissions=false on "+
						"auth0_user data sources, and similar fetch_* parameters on other data sources.",
				)
			case percentRemaining <= 10 && percentRemaining > 5:
				tflog.Warn(ctx, "Approaching rate limit",
					map[string]interface{}{
						"rate_limit_remaining": remaining,
						"rate_limit_total":     limit,
						"percent_remaining":    fmt.Sprintf("%.1f%%", percentRemaining),
					},
				)
				tflog.Info(ctx,
					"Less than 10% of rate limit remaining. "+
						"Consider using fetch_* parameters on data sources to reduce API calls. "+
						"For example: fetch_roles=false, fetch_permissions=false on auth0_user.",
				)
			case percentRemaining <= 25 && percentRemaining > 10:
				tflog.Debug(ctx, "Rate limit consumption",
					map[string]interface{}{
						"rate_limit_remaining": remaining,
						"rate_limit_total":     limit,
						"percent_remaining":    fmt.Sprintf("%.1f%%", percentRemaining),
					},
				)
			}
		}
	}

	return resp, err
}

func newRateLimitLoggingTransport(tripper http.RoundTripper, metrics *rateLimitMetrics) http.RoundTripper {
	return &rateLimitLoggingTransport{
		transport: tripper,
		metrics:   metrics,
	}
}

// customClientWithRetries builds the HTTP client both SDK clients share.
//
// With rate_limit set, the pacer takes the place of the retry-forever 429
// transport: it spaces requests to fit the tenant's limits and retries 429s
// itself, up to max_wait. It sits inside the server-error retries, so every
// attempt, retries included, waits for its turn. Without rate_limit, the chain
// is exactly as before.
func customClientWithRetries(rateLimit ratelimit.Config) *http.Client {
	if rateLimit.Enabled() {
		return &http.Client{
			Transport: newRateLimitLoggingTransport(
				retryableErrorTransport(
					ratelimit.New(http.DefaultTransport, rateLimit),
				),
				globalMetrics,
			),
		}
	}

	client := &http.Client{
		Transport: newRateLimitLoggingTransport(
			rateLimitTransport(
				retryableErrorTransport(
					http.DefaultTransport,
				),
			),
			globalMetrics, // Pass metrics tracker.
		),
	}

	return client
}

func rateLimitTransport(tripper http.RoundTripper) http.RoundTripper {
	return rehttp.NewTransport(tripper, rateLimitRetry, rateLimitDelay)
}

func rateLimitRetry(attempt rehttp.Attempt) bool {
	if attempt.Response == nil {
		return false
	}

	return attempt.Response.StatusCode == http.StatusTooManyRequests
}

func rateLimitDelay(attempt rehttp.Attempt) time.Duration {
	resetAt := attempt.Response.Header.Get("X-RateLimit-Reset")

	resetAtUnix, err := strconv.ParseInt(resetAt, 10, 64)
	if err != nil {
		resetAtUnix = time.Now().Add(5 * time.Second).Unix()
	}

	return time.Duration(resetAtUnix-time.Now().Unix()) * time.Second
}

func retryableErrorTransport(tripper http.RoundTripper) http.RoundTripper {
	return rehttp.NewTransport(
		tripper,
		rehttp.RetryAll(
			rehttp.RetryMaxRetries(3),
			rehttp.RetryAny(
				rehttp.RetryStatuses(
					http.StatusServiceUnavailable,
					http.StatusInternalServerError,
					http.StatusBadGateway,
					http.StatusGatewayTimeout,
					// Cloudflare-specific server error that is generated
					// because Cloudflare did not receive an HTTP response
					// from the origin server after an HTTP Connection was made.
					524,
				),
				rehttp.RetryIsErr(retryableErrorRetryFunc),
			),
		),
		rehttp.ExpJitterDelay(500*time.Millisecond, 10*time.Second),
	)
}

func retryableErrorRetryFunc(err error) bool {
	if err == nil {
		return false
	}

	// Waiting longer than rate_limit.max_wait, or a cancelled request, is final.
	var maxWaitErr *ratelimit.MaxWaitError
	if errors.As(err, &maxWaitErr) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	if v, ok := err.(*url.Error); ok {
		// Don't retry if the error was due to too many redirects.
		if regexp.MustCompile(`stopped after \d+ redirects\z`).MatchString(v.Error()) {
			return false
		}

		// Don't retry if the error was due to an invalid protocol scheme.
		if regexp.MustCompile(`unsupported protocol scheme`).MatchString(v.Error()) {
			return false
		}

		// Don't retry if the certificate issuer is unknown.
		if _, ok := v.Err.(*tls.CertificateVerificationError); ok {
			return false
		}

		// Don't retry if the certificate issuer is unknown.
		if _, ok := v.Err.(x509.UnknownAuthorityError); ok {
			return false
		}
	}

	// The error is likely recoverable so retry.
	return true
}

// getAccessTokenFromCliConfigFile reads the Auth0 CLI config file and returns the access token for the given tenant.
func getAccessTokenFromCliConfigFile(domain string) (string, error) {
	if _, err := os.Stat(cliConfigPath); os.IsNotExist(err) {
		return "", nil
	}

	buffer, err := os.ReadFile(path.Clean(cliConfigPath))
	if err != nil {
		return "", fmt.Errorf("failed to read config.json: %w", err)
	}

	c := &CliConfig{}
	err = json.Unmarshal(buffer, c)
	if err != nil {
		return "", fmt.Errorf("failed to parse config.json: %w", err)
	}

	tenant, ok := c.Tenants[domain]
	if !ok {
		return "", nil
	}

	return tenant.AccessToken, nil
}
