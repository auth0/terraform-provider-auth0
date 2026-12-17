package organizationtemplate

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	managementv3 "github.com/auth0/go-auth0/v3/management/client"
	"github.com/auth0/go-auth0/v3/management/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *managementv3.Management {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := managementv3.New("example.auth0.com", option.WithBaseURL(server.URL), option.WithToken("token"))
	require.NoError(t, err)

	return client
}

func TestFetchAllTemplateOrganizationIDs(t *testing.T) {
	t.Run("it reads every page", func(t *testing.T) {
		var requests []string

		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			requests = append(requests, r.URL.RequestURI())

			w.Header().Set("Content-Type", "application/json")

			if r.URL.Query().Get("from") == "" {
				_, _ = w.Write([]byte(`{"organizations":[{"id":"org_1"},{"id":"org_2"}],"next":"cursor"}`))
				return
			}

			_, _ = w.Write([]byte(`{"organizations":[{"id":"org_3"}]}`))
		})

		organizationIDs, err := fetchAllTemplateOrganizationIDs(context.Background(), client, "ort_1")

		require.NoError(t, err)
		assert.Equal(t, []string{"org_1", "org_2", "org_3"}, organizationIDs)
		assert.Equal(t, []string{
			"/organization-templates/ort_1/organizations?take=10",
			"/organization-templates/ort_1/organizations?from=cursor&take=10",
		}, requests)
	})

	t.Run("it returns an empty list when no organization uses the template", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"organizations":[]}`))
		})

		organizationIDs, err := fetchAllTemplateOrganizationIDs(context.Background(), client, "ort_1")

		require.NoError(t, err)
		assert.NotNil(t, organizationIDs)
		assert.Empty(t, organizationIDs)
	})

	t.Run("it returns the error of the API", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"statusCode":404,"error":"Not Found","message":"organization template ort_1 does not exist"}`))
		})

		organizationIDs, err := fetchAllTemplateOrganizationIDs(context.Background(), client, "ort_1")

		require.Error(t, err)
		assert.Nil(t, organizationIDs)
	})
}
