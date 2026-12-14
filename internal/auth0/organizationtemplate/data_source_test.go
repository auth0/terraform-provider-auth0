package organizationtemplate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDataSourceSchema(t *testing.T) {
	dataSourceSchema := dataSourceSchema()

	// The template is found either by its ID or by the organization that uses it.
	for _, name := range []string{"template_id", "organization_id"} {
		attribute, ok := dataSourceSchema[name]
		require.True(t, ok, name)
		assert.True(t, attribute.Optional, "%s must be optional", name)
		assert.False(t, attribute.Required, "%s must not be required", name)
		assert.ElementsMatch(t, []string{"template_id", "organization_id"}, attribute.ExactlyOneOf)
	}

	assert.True(t, dataSourceSchema["template_id"].Computed)
	assert.False(t, dataSourceSchema["organization_id"].Computed)

	for name, attribute := range dataSourceSchema {
		if name == "template_id" || name == "organization_id" {
			continue
		}

		assert.True(t, attribute.Computed, "%s must be computed", name)
		assert.False(t, attribute.Required, "%s must not be required", name)
		assert.False(t, attribute.Optional, "%s must not be optional", name)
	}

	// The data source holds every attribute of the resource.
	for name := range NewResource().Schema {
		assert.Contains(t, dataSourceSchema, name)
	}
}
