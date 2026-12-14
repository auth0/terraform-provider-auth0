package organizationtemplate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAssignmentResourceSchema(t *testing.T) {
	resourceSchema := NewAssignmentResource().Schema

	assert.True(t, resourceSchema["organization_id"].Required)
	assert.True(t, resourceSchema["organization_id"].ForceNew)

	// A template change is an in-place update, because the assignment is replaced.
	assert.True(t, resourceSchema["template_id"].Required)
	assert.False(t, resourceSchema["template_id"].ForceNew)

	assert.Len(t, resourceSchema, 2)
}
