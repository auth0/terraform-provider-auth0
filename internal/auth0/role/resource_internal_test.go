package role

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/auth0/go-auth0"
	"github.com/auth0/go-auth0/management"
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

func TestCheckImportedRole(t *testing.T) {
	systemRole := &management.Role{
		ID:      auth0.String("rol_sys_org_super_admin"),
		Name:    auth0.String("Organization Super Admin"),
		OwnerID: auth0.String("auth0"),
	}
	organizationRole := &management.Role{
		ID:      auth0.String("rol_org"),
		Name:    auth0.String("role"),
		OwnerID: auth0.String("org_123"),
	}

	newData := func(name string) *schema.ResourceData {
		values := map[string]interface{}{}
		if name != "" {
			values["name"] = name
		}

		return roleData(t, "rol_sys_org_super_admin", values)
	}

	t.Run("it rejects the import of a System Role", func(t *testing.T) {
		err := checkImportedRole(newData(""), systemRole)

		require.Error(t, err)
		assert.ErrorContains(t, err, `role "rol_sys_org_super_admin" is a System Role and cannot be imported`)
		assert.ErrorContains(t, err, "auth0_role data source")
	})

	t.Run("it keeps the existing state of a System Role readable", func(t *testing.T) {
		assert.NoError(t, checkImportedRole(newData("Organization Super Admin"), systemRole))
	})

	t.Run("it accepts the import of an organization role", func(t *testing.T) {
		assert.NoError(t, checkImportedRole(newData(""), organizationRole))
	})

	t.Run("it accepts the import of a tenant role", func(t *testing.T) {
		assert.NoError(t, checkImportedRole(newData(""), &management.Role{ID: auth0.String("rol_tenant")}))
	})
}
