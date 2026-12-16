package role

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/auth0/go-auth0/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/config"
)

// newRoleAPI returns a client that talks to a test server, and the number of requests the server received.
func newRoleAPI(t *testing.T) (*config.Config, *atomic.Int32) {
	t.Helper()

	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)

		if request.Method == http.MethodDelete && request.URL.Path == "/api/v2/roles/rol_tenant" {
			writer.WriteHeader(http.StatusNoContent)
			return
		}

		http.NotFound(writer, request)
	}))
	t.Cleanup(server.Close)

	api, err := management.New(server.URL, management.WithInsecure())
	require.NoError(t, err)

	return config.New(api), &requests
}

func roleData(t *testing.T, id string, values map[string]interface{}) *schema.ResourceData {
	t.Helper()

	data := schema.TestResourceDataRaw(t, NewResource().Schema, values)
	data.SetId(id)

	return data
}

func TestDeleteRole(t *testing.T) {
	t.Run("it only removes a System Role from the state", func(t *testing.T) {
		meta, requests := newRoleAPI(t)
		data := roleData(t, "rol_sys_org_super_admin", map[string]interface{}{
			"name":     "Organization Super Admin",
			"type":     "organization",
			"owner_id": "auth0",
		})

		diagnostics := deleteRole(t.Context(), data, meta)

		assert.Zero(t, requests.Load())
		assert.Empty(t, data.Id())
		require.Len(t, diagnostics, 1)
		assert.Equal(t, diag.Warning, diagnostics[0].Severity)
		assert.Equal(t, "The System Role was not deleted", diagnostics[0].Summary)
	})

	t.Run("it deletes a tenant role with the API", func(t *testing.T) {
		meta, requests := newRoleAPI(t)
		data := roleData(t, "rol_tenant", map[string]interface{}{"name": "role"})

		diagnostics := deleteRole(t.Context(), data, meta)

		assert.False(t, diagnostics.HasError())
		assert.Empty(t, diagnostics)
		assert.EqualValues(t, 1, requests.Load())
	})

	t.Run("it deletes an organization role of an organization with the API", func(t *testing.T) {
		meta, requests := newRoleAPI(t)
		data := roleData(t, "rol_tenant", map[string]interface{}{
			"name":     "role",
			"type":     "organization",
			"owner_id": "org_123",
		})

		diagnostics := deleteRole(t.Context(), data, meta)

		assert.Empty(t, diagnostics)
		assert.EqualValues(t, 1, requests.Load())
	})
}
