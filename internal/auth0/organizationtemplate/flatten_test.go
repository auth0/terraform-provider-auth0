package organizationtemplate

import (
	"testing"
	"time"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFlattenData(t *testing.T) *schema.ResourceData {
	t.Helper()

	return schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{})
}

func TestFlattenOrganizationTemplate(t *testing.T) {
	t.Run("it flattens every attribute", func(t *testing.T) {
		createdAt := time.Date(2026, 12, 8, 8, 15, 15, 0, time.UTC)
		updatedAt := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

		template := remoteTemplate()
		template.CreatedAt = &createdAt
		template.UpdatedAt = &updatedAt

		data := newFlattenData(t)
		require.NoError(t, flattenOrganizationTemplate(data, template))

		assert.Equal(t, "template", data.Get("name"))
		assert.Equal(t, false, data.Get("is_default"))
		assert.Equal(t, "allow", data.Get("organization_deletion_behavior"))
		assert.Equal(t, "allow", data.Get("connection_deletion_behavior"))
		assert.Equal(t, false, data.Get("enforce_permission_ceiling"))
		assert.Equal(t, false, data.Get("enforce_self_assignment_restriction"))
		assert.Equal(t, "cp_1", data.Get("connection_profile_id"))
		assert.Equal(t, "uap_1", data.Get("user_attribute_profile_id"))
		assert.Equal(t, "client_1", data.Get("invitation_landing_client_id"))
		assert.ElementsMatch(t, []interface{}{"oidc", "samlp"}, data.Get("allowed_strategies").(*schema.Set).List())
		assert.ElementsMatch(t, []interface{}{"rol_1"}, data.Get("admin_roles_assignment").(*schema.Set).List())
		assert.Equal(t, "2026-12-08T08:15:15Z", data.Get("created_at"))
		assert.Equal(t, "2026-12-09T10:00:00Z", data.Get("updated_at"))

		discovery := data.Get("use_for_organization_discovery").([]interface{})
		require.Len(t, discovery, 1)
		discoveryBlock := discovery[0].(map[string]interface{})
		assert.Equal(t, false, discoveryBlock["default_value"])
		assert.ElementsMatch(t, []interface{}{false}, discoveryBlock["allowed_values"].(*schema.Set).List())

		thirdParty := data.Get("third_party_client_access").([]interface{})
		require.Len(t, thirdParty, 1)
		thirdPartyBlock := thirdParty[0].(map[string]interface{})
		assert.Equal(t, "block", thirdPartyBlock["default_value"])
		assert.ElementsMatch(t, []interface{}{"block"}, thirdPartyBlock["allowed_values"].(*schema.Set).List())
	})

	t.Run("it flattens both discovery values", func(t *testing.T) {
		template := remoteTemplate()
		template.UseForOrganizationDiscovery = &management.OrganizationTemplateUseForOrganizationDiscovery{
			DefaultValue:  true,
			AllowedValues: []bool{true, false},
		}

		data := newFlattenData(t)
		require.NoError(t, flattenOrganizationTemplate(data, template))

		discoveryBlock := data.Get("use_for_organization_discovery").([]interface{})[0].(map[string]interface{})
		assert.Equal(t, true, discoveryBlock["default_value"])
		assert.ElementsMatch(t, []interface{}{true, false}, discoveryBlock["allowed_values"].(*schema.Set).List())
	})

	t.Run("it flattens a template without references, lists and blocks", func(t *testing.T) {
		template := remoteTemplate()
		template.ConnectionProfileID = nil
		template.UserAttributeProfileID = nil
		template.InvitationLandingClientID = nil
		template.AllowedStrategies = nil
		template.AdminRolesAssignment = nil
		template.UseForOrganizationDiscovery = nil
		template.ThirdPartyClientAccess = nil

		data := newFlattenData(t)
		require.NoError(t, flattenOrganizationTemplate(data, template))

		assert.Equal(t, "", data.Get("connection_profile_id"))
		assert.Equal(t, "", data.Get("user_attribute_profile_id"))
		assert.Equal(t, "", data.Get("invitation_landing_client_id"))
		assert.Equal(t, 0, data.Get("allowed_strategies").(*schema.Set).Len())
		assert.Equal(t, 0, data.Get("admin_roles_assignment").(*schema.Set).Len())
		assert.Empty(t, data.Get("use_for_organization_discovery"))
		assert.Empty(t, data.Get("third_party_client_access"))
		assert.Equal(t, "", data.Get("created_at"))
		assert.Equal(t, "", data.Get("updated_at"))
	})
}
