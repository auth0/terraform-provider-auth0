package acctest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"runtime"
	"strings"
	"testing"

	"github.com/auth0/go-auth0"
	"github.com/auth0/go-auth0/management"
	"github.com/stretchr/testify/require"
	"gopkg.in/dnaeon/go-vcr.v3/cassette"
	"gopkg.in/dnaeon/go-vcr.v3/recorder"
)

const (
	recordingsDIR    = "test/data/recordings/"
	recordingsTenant = "terraform-provider-auth0-dev"

	// RecordingsDomain is used for testing with our recorded http interactions.
	RecordingsDomain = recordingsTenant + ".eu.auth0.com"
)

// NewHTTPRecorder creates a new instance of our http recorder used in tests.
func newHTTPRecorder(t *testing.T) *recorder.Recorder {
	t.Helper()

	recorderTransport, err := recorder.NewWithOptions(
		&recorder.Options{
			CassetteName:       cassetteName(t.Name()),
			Mode:               recorder.ModeRecordOnce,
			SkipRequestLatency: true,
		},
	)
	require.NoError(t, err)

	removeSensitiveDataFromRecordings(t, recorderTransport)

	t.Cleanup(func() {
		err := recorderTransport.Stop()
		require.NoError(t, err)
	})

	return recorderTransport
}

func cassetteName(testName string) string {
	_, file, _, _ := runtime.Caller(0)
	rootDir := path.Join(path.Dir(file), "../..")
	return path.Join(rootDir, recordingsDIR, testName)
}

func removeSensitiveDataFromRecordings(t *testing.T, recorderTransport *recorder.Recorder) {
	recorderTransport.AddHook(
		func(i *cassette.Interaction) error {
			skip429Response(i)
			redactHeaders(i)

			domain := os.Getenv("AUTH0_DOMAIN")
			require.NotEmpty(t, domain, "removeSensitiveDataFromRecordings(): AUTH0_DOMAIN is empty")

			redactSensitiveDataInSigningKeys(t, i, domain)
			redactSensitiveDataInClient(t, i, domain)
			redactSensitiveDataInMetricStream(t, i, domain)
			redactDomain(i, domain)

			return nil
		},
		recorder.BeforeSaveHook,
	)
}

func skip429Response(i *cassette.Interaction) {
	if i.Response.Code == http.StatusTooManyRequests {
		i.DiscardOnSave = true
	}
}

func redactHeaders(i *cassette.Interaction) {
	allowedHeaders := map[string]bool{
		"Content-Type": true,
		"User-Agent":   true,
	}

	for header := range i.Request.Headers {
		if _, ok := allowedHeaders[header]; !ok {
			delete(i.Request.Headers, header)
		}
	}
	for header := range i.Response.Headers {
		if _, ok := allowedHeaders[header]; !ok {
			delete(i.Response.Headers, header)
		}
	}
}

func redactDomain(i *cassette.Interaction, domain string) {
	i.Request.Host = strings.ReplaceAll(i.Request.Host, domain, RecordingsDomain)
	i.Request.URL = strings.ReplaceAll(i.Request.URL, domain, RecordingsDomain)

	domainParts := strings.Split(domain, ".")

	i.Response.Body = replaceTenantName(i.Response.Body, domainParts[0], recordingsTenant)
	i.Request.Body = replaceTenantName(i.Request.Body, domainParts[0], recordingsTenant)
}

// replaceTenantName replaces the tenant name in text, and skips the matches that are part of an identifier.
//
// Eg: For a tenant named `config` (domain: config.test-aws.auth0c.com), this keeps `jwt_configuration` and `default_config` intact,
// which a plain replace would corrupt.
//
// A match is skipped only when a letter, a digit, or an underscore follows it, or an underscore comes before it.
// Every other match is replaced, as a plain replace does. This includes matches that follow an escape or an
// encoded character, such as `\n` or `%2F`, and full host names, because a `.` after the tenant name does not
// continue an identifier.
//
// Trade-off: a tenant name that is joined to other text by an underscore, or that is followed by a letter or a digit
// (Eg: `acme_corp`, `acme2`), stays in the recording. Review new recordings for the tenant name before you commit them.
func replaceTenantName(text, tenantName, replacement string) string {
	if tenantName == "" {
		return text
	}

	var result strings.Builder

	offset := 0
	for {
		index := strings.Index(text[offset:], tenantName)
		if index < 0 {
			result.WriteString(text[offset:])
			return result.String()
		}

		start := offset + index
		end := start + len(tenantName)

		result.WriteString(text[offset:start])

		if isPartOfIdentifier(text, start, end) {
			result.WriteString(tenantName)
		} else {
			result.WriteString(replacement)
		}

		offset = end
	}
}

// isPartOfIdentifier reports whether text[start:end] continues into a longer identifier.
func isPartOfIdentifier(text string, start, end int) bool {
	return (start > 0 && text[start-1] == '_') ||
		(end < len(text) && isWordCharacter(text[end]))
}

func isWordCharacter(character byte) bool {
	return character == '_' ||
		(character >= '0' && character <= '9') ||
		(character >= 'a' && character <= 'z') ||
		(character >= 'A' && character <= 'Z')
}

func redactSensitiveDataInClient(t *testing.T, i *cassette.Interaction, domain string) {
	baseURL := "https://" + domain + "/api/v2/clients"
	urlPath := strings.Split(i.Request.URL, "?")[0] // Strip query params.

	create := i.Request.URL == baseURL &&
		i.Request.Method == http.MethodPost

	readList := urlPath == baseURL &&
		i.Request.Method == http.MethodGet

	readOne := strings.Contains(i.Request.URL, baseURL+"/") &&
		!strings.Contains(i.Request.URL, "credentials") &&
		i.Request.Method == http.MethodGet

	update := strings.Contains(i.Request.URL, baseURL+"/") &&
		!strings.Contains(i.Request.URL, "credentials") &&
		i.Request.Method == http.MethodPatch

	// The rotate-secret response is a full client that holds the new secret.
	rotateSecret := strings.HasPrefix(urlPath, baseURL+"/") &&
		strings.HasSuffix(urlPath, "/rotate-secret") &&
		i.Request.Method == http.MethodPost

	if create || readList || readOne || update || rotateSecret {
		if i.Response.Code == http.StatusNotFound {
			return
		}

		redacted := "[REDACTED]"

		// Handle list response.
		if readList {
			var response management.ClientList
			err := json.Unmarshal([]byte(i.Response.Body), &response)
			require.NoError(t, err)

			for _, client := range response.Clients {
				client.SigningKeys = []map[string]string{
					{"cert": redacted},
				}
				if client.GetClientSecret() != "" {
					client.ClientSecret = &redacted
				}
			}

			responseBody, err := json.Marshal(response)
			require.NoError(t, err)
			i.Response.Body = string(responseBody)
			return
		}

		// Handle single client response.
		var client management.Client
		err := json.Unmarshal([]byte(i.Response.Body), &client)
		require.NoError(t, err)

		client.SigningKeys = []map[string]string{
			{"cert": redacted},
		}

		if client.GetClientSecret() != "" {
			client.ClientSecret = &redacted
		}

		clientBody, err := json.Marshal(client) //nolint:gosec // G117: ClientSecret is already redacted above.
		require.NoError(t, err)

		i.Response.Body = string(clientBody)
	}
}

// redactSensitiveDataInMetricStream redacts the destination `api_key` in the request body of a metric stream.
// The API never returns the key, so only requests carry it.
func redactSensitiveDataInMetricStream(t *testing.T, i *cassette.Interaction, domain string) {
	baseURL := "https://" + domain + "/api/v2/metric-streams"
	urlPath := strings.Split(i.Request.URL, "?")[0] // Strip query params.

	if urlPath != baseURL && !strings.HasPrefix(urlPath, baseURL+"/") {
		return
	}

	if !strings.Contains(i.Request.Body, `"api_key"`) {
		return
	}

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(i.Request.Body), &body))

	destination, _ := body["destination"].(map[string]interface{})
	configuration, _ := destination["configuration"].(map[string]interface{})
	if _, ok := configuration["api_key"]; !ok {
		return
	}

	configuration["api_key"] = "[REDACTED]"

	redactedBody, err := json.Marshal(body)
	require.NoError(t, err)

	i.Request.Body = string(redactedBody)
}

func redactSensitiveDataInSigningKeys(t *testing.T, i *cassette.Interaction, domain string) {
	read := i.Request.URL == "https://"+domain+"/api/v2/keys/signing" && i.Request.Method == http.MethodGet
	if read {
		currentSigningKey := &management.SigningKey{
			KID:         auth0.String("111111111111111111111"),
			Cert:        auth0.String("-----BEGIN CERTIFICATE-----\\r\\n[REDACTED]\\r\\n-----END CERTIFICATE-----"),
			PKCS7:       auth0.String("-----BEGIN PKCS7-----\\r\\n[REDACTED]\\r\\n-----END PKCS7-----"),
			Current:     auth0.Bool(true),
			Next:        auth0.Bool(false),
			Previous:    auth0.Bool(true),
			Fingerprint: auth0.String("[REDACTED]"),
			Thumbprint:  auth0.String("[REDACTED]"),
			Revoked:     auth0.Bool(false),
		}
		previousSigningKey := &management.SigningKey{
			KID:         auth0.String("222222222222222222222"),
			Cert:        auth0.String("-----BEGIN CERTIFICATE-----\\r\\n[REDACTED]\\r\\n-----END CERTIFICATE-----"),
			PKCS7:       auth0.String("-----BEGIN PKCS7-----\\r\\n[REDACTED]\\r\\n-----END PKCS7-----"),
			Current:     auth0.Bool(false),
			Next:        auth0.Bool(true),
			Previous:    auth0.Bool(true),
			Fingerprint: auth0.String("[REDACTED]"),
			Thumbprint:  auth0.String("[REDACTED]"),
			Revoked:     auth0.Bool(false),
		}

		currentSigningKeyBody, err := json.Marshal(currentSigningKey)
		require.NoError(t, err)

		previousSigningKeyBody, err := json.Marshal(previousSigningKey)
		require.NoError(t, err)

		i.Response.Body = fmt.Sprintf(`[%s,%s]`, currentSigningKeyBody, previousSigningKeyBody)
	}
}
