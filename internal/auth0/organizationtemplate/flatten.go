package organizationtemplate

import (
	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
	"github.com/auth0/terraform-provider-auth0/internal/value"
)

func flattenOrganizationTemplate(data *schema.ResourceData, template *management.OrganizationTemplate) error {
	result := multierror.Append(
		data.Set("name", template.GetName()),
		data.Set("is_default", template.GetIsDefault()),
		data.Set("organization_deletion_behavior", string(template.GetOrganizationDeletionBehavior())),
		data.Set("connection_deletion_behavior", string(template.GetConnectionDeletionBehavior())),
		data.Set("enforce_permission_ceiling", template.GetEnforcePermissionCeiling()),
		data.Set("enforce_self_assignment_restriction", template.GetEnforceSelfAssignmentRestriction()),
		data.Set("connection_profile_id", template.GetConnectionProfileID()),
		data.Set("user_attribute_profile_id", template.GetUserAttributeProfileID()),
		data.Set("invitation_landing_client_id", template.GetInvitationLandingClientID()),
		data.Set("allowed_strategies", internalSchema.ToStrSlice(template.GetAllowedStrategies()...)),
		data.Set("admin_roles_assignment", template.GetAdminRolesAssignment()),
		data.Set("use_for_organization_discovery", flattenUseForOrganizationDiscovery(template.UseForOrganizationDiscovery)),
		data.Set("third_party_client_access", flattenThirdPartyClientAccess(template.ThirdPartyClientAccess)),
		data.Set("created_at", value.FormatTime(template.GetCreatedAt())),
		data.Set("updated_at", value.FormatTime(template.GetUpdatedAt())),
	)

	return result.ErrorOrNil()
}

func flattenUseForOrganizationDiscovery(discovery *management.OrganizationTemplateUseForOrganizationDiscovery) []interface{} {
	if discovery == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"default_value":  discovery.GetDefaultValue(),
			"allowed_values": discovery.GetAllowedValues(),
		},
	}
}

func flattenThirdPartyClientAccess(access *management.OrganizationTemplateThirdPartyClientAccess) []interface{} {
	if access == nil {
		return nil
	}

	return []interface{}{
		map[string]interface{}{
			"default_value":  string(access.GetDefaultValue()),
			"allowed_values": internalSchema.ToStrSlice(access.GetAllowedValues()...),
		},
	}
}
