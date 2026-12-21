package organizationtemplate

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	managementv3 "github.com/auth0/go-auth0/v3/management/client"
	"github.com/auth0/go-auth0/v3/management/option"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/config"
)

const (
	defaultTemplateMessage = "The default organization template cannot be deleted. " +
		"Set another template as the default first."
	inUseTemplateMessage = "This organization template is assigned to one or more organizations and cannot be " +
		"deleted. Unassign it from them first."
)

// fakeAPI returns a client that talks to a test server. The server answers every request with
// the given status and body, and counts the requests that it gets.
func fakeAPI(t *testing.T, status int, body string) (*config.Config, *atomic.Int32, *atomic.Value) {
	t.Helper()

	var requests atomic.Int32
	var lastRequest atomic.Value

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		lastRequest.Store(request.Method + " " + request.URL.Path)

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	api := managementv3.NewWithOptions(
		option.WithBaseURL(server.URL),
		option.WithToken("token"),
		option.WithoutRetries(),
	)

	return config.NewWithV3(nil, api), &requests, &lastRequest
}

func templateData(t *testing.T) *schema.ResourceData {
	t.Helper()

	data := schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{"name": "template"})
	data.SetId(testTemplateID)

	return data
}

func TestDeleteOrganizationTemplate(t *testing.T) {
	t.Run("it deletes the template with the API", func(t *testing.T) {
		meta, requests, lastRequest := fakeAPI(t, http.StatusNoContent, "")
		data := templateData(t)

		diagnostics := deleteOrganizationTemplate(t.Context(), data, meta)

		assert.Empty(t, diagnostics)
		assert.EqualValues(t, 1, requests.Load())
		assert.Equal(t, "DELETE /organization-templates/"+testTemplateID, lastRequest.Load())
	})

	t.Run("it removes the template from the state when the API does not find it", func(t *testing.T) {
		meta, requests, _ := fakeAPI(t, http.StatusNotFound,
			`{"statusCode":404,"error":"Not Found","message":"Organization template not found."}`)
		data := templateData(t)

		diagnostics := deleteOrganizationTemplate(t.Context(), data, meta)

		assert.Empty(t, diagnostics)
		assert.Empty(t, data.Id())
		assert.EqualValues(t, 1, requests.Load())
	})

	t.Run("it returns the error of the API for the default template", func(t *testing.T) {
		meta, _, _ := fakeAPI(t, http.StatusConflict,
			`{"statusCode":409,"error":"Conflict","message":"`+defaultTemplateMessage+`","errorCode":"conflict"}`)
		data := templateData(t)

		diagnostics := deleteOrganizationTemplate(t.Context(), data, meta)

		require.True(t, diagnostics.HasError())
		assert.Contains(t, diagnostics[0].Summary, defaultTemplateMessage)
		assert.Equal(t, testTemplateID, data.Id())
	})

	t.Run("it returns the error of the API for a template that is assigned to organizations", func(t *testing.T) {
		meta, _, _ := fakeAPI(t, http.StatusConflict,
			`{"statusCode":409,"error":"Conflict","message":"`+inUseTemplateMessage+`","errorCode":"template_in_use"}`)
		data := templateData(t)

		diagnostics := deleteOrganizationTemplate(t.Context(), data, meta)

		require.True(t, diagnostics.HasError())
		assert.Contains(t, diagnostics[0].Summary, inUseTemplateMessage)
		assert.Equal(t, testTemplateID, data.Id())
	})
}

func TestUpdateOrganizationTemplate(t *testing.T) {
	t.Run("it returns the error of the API when the template does not exist", func(t *testing.T) {
		meta, requests, lastRequest := fakeAPI(t, http.StatusNotFound,
			`{"statusCode":404,"error":"Not Found","message":"Organization template not found."}`)
		values := unchangedConfig()
		values["name"] = cty.StringVal("renamed")
		data := updateData(t, remoteTemplate(), rawConfig(t, values))

		diagnostics := updateOrganizationTemplate(t.Context(), data, meta)

		require.True(t, diagnostics.HasError())
		assert.Contains(t, diagnostics[0].Summary, "Organization template not found.")
		assert.Equal(t, testTemplateID, data.Id())
		assert.EqualValues(t, 1, requests.Load())
		assert.Equal(t, "PATCH /organization-templates/"+testTemplateID, lastRequest.Load())
	})
}
