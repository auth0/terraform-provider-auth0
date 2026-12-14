package organizationtemplate

import (
	"testing"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExistingOrganizationTemplateDiagnostics(t *testing.T) {
	name := "template"
	id := "ort_existing"

	diagnostics := existingOrganizationTemplateDiagnostics(&management.OrganizationTemplate{ID: &id, Name: &name})

	require.Len(t, diagnostics, 1)
	assert.Equal(t, diag.Error, diagnostics[0].Severity)
	assert.Equal(t, "An organization template with this name already exists", diagnostics[0].Summary)
	assert.Contains(t, diagnostics[0].Detail, `The name "template" is used by the template ort_existing.`)
	assert.Contains(t, diagnostics[0].Detail, "terraform import auth0_organization_template.<resource_name> ort_existing")
	assert.Contains(t, diagnostics[0].Detail, `id = "ort_existing"`)
	assert.Contains(t, diagnostics[0].Detail, `template_id = "ort_existing"`)
}
