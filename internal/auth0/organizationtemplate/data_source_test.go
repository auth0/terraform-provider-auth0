package organizationtemplate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDataSourceSchema(t *testing.T) {
	dataSourceSchema := dataSourceSchema()

	templateID, ok := dataSourceSchema["template_id"]
	assert.True(t, ok)
	assert.True(t, templateID.Required)
	assert.False(t, templateID.Computed)

	for name, attribute := range dataSourceSchema {
		if name == "template_id" {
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
