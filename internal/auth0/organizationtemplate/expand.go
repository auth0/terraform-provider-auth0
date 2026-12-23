package organizationtemplate

import (
	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
	"github.com/auth0/terraform-provider-auth0/internal/value"
)

// expandOrganizationTemplateCreate builds the request that creates a template.
func expandOrganizationTemplateCreate(rawConfig cty.Value) *management.CreateOrganizationTemplateRequestContent {
	request := &management.CreateOrganizationTemplateRequestContent{
		Name: rawConfig.GetAttr("name").AsString(),
		OrganizationDeletionBehavior: management.OrganizationDeletionBehaviorEnum(
			rawConfig.GetAttr("organization_deletion_behavior").AsString(),
		),
		EnforcePermissionCeiling:         rawConfig.GetAttr("enforce_permission_ceiling").True(),
		EnforceSelfAssignmentRestriction: rawConfig.GetAttr("enforce_self_assignment_restriction").True(),
		IsDefault:                        value.Bool(rawConfig.GetAttr("is_default")),
		ConnectionProfileID:              value.String(rawConfig.GetAttr("connection_profile_id")),
		UserAttributeProfileID:           value.String(rawConfig.GetAttr("user_attribute_profile_id")),
		InvitationLandingClientID:        value.String(rawConfig.GetAttr("invitation_landing_client_id")),
	}

	if behavior := value.String(rawConfig.GetAttr("connection_deletion_behavior")); behavior != nil {
		enum := management.ConnectionDeletionBehaviorEnum(*behavior)
		request.ConnectionDeletionBehavior = &enum
	}

	if strategies := value.Strings(rawConfig.GetAttr("allowed_strategies")); strategies != nil {
		request.AllowedStrategies = internalSchema.ToEnumSlice[management.OrganizationTemplateAllowedStrategyEnum](*strategies...)
	}

	if roles := value.Strings(rawConfig.GetAttr("admin_roles_assignment")); roles != nil {
		request.AdminRolesAssignment = *roles
	}

	request.UseForOrganizationDiscovery = expandUseForOrganizationDiscovery(rawConfig.GetAttr("use_for_organization_discovery"))
	request.ThirdPartyClientAccess = expandThirdPartyClientAccess(rawConfig.GetAttr("third_party_client_access"))

	return request
}

// expandOrganizationTemplateUpdate builds the request that updates a template. It only sets the
// arguments that changed, because the API keeps the others as they are.
func expandOrganizationTemplateUpdate(data *schema.ResourceData) *management.UpdateOrganizationTemplateRequestContent {
	rawConfig := data.GetRawConfig()
	request := &management.UpdateOrganizationTemplateRequestContent{}

	if data.HasChange("name") {
		request.SetName(value.String(rawConfig.GetAttr("name")))
	}

	if data.HasChange("is_default") {
		// An unset argument means the template is not the default.
		isDefault := false
		if configured := value.Bool(rawConfig.GetAttr("is_default")); configured != nil {
			isDefault = *configured
		}
		request.SetIsDefault(&isDefault)
	}

	if data.HasChange("organization_deletion_behavior") {
		behavior := management.OrganizationDeletionBehaviorEnum(
			rawConfig.GetAttr("organization_deletion_behavior").AsString(),
		)
		request.SetOrganizationDeletionBehavior(&behavior)
	}

	if data.HasChange("connection_deletion_behavior") {
		if behavior := value.String(rawConfig.GetAttr("connection_deletion_behavior")); behavior != nil {
			enum := management.ConnectionDeletionBehaviorEnum(*behavior)
			request.SetConnectionDeletionBehavior(&enum)
		}
	}

	if data.HasChange("enforce_permission_ceiling") {
		request.SetEnforcePermissionCeiling(value.Bool(rawConfig.GetAttr("enforce_permission_ceiling")))
	}

	if data.HasChange("enforce_self_assignment_restriction") {
		request.SetEnforceSelfAssignmentRestriction(value.Bool(rawConfig.GetAttr("enforce_self_assignment_restriction")))
	}

	if data.HasChange("connection_profile_id") {
		request.SetConnectionProfileID(value.String(rawConfig.GetAttr("connection_profile_id")))
	}

	if data.HasChange("user_attribute_profile_id") {
		request.SetUserAttributeProfileID(value.String(rawConfig.GetAttr("user_attribute_profile_id")))
	}

	if data.HasChange("invitation_landing_client_id") {
		request.SetInvitationLandingClientID(value.String(rawConfig.GetAttr("invitation_landing_client_id")))
	}

	// These two sets are not computed, so removing one from the configuration empties it. The
	// setters send the empty list.
	if data.HasChange("allowed_strategies") {
		strategies := []string{}
		if configured := value.Strings(rawConfig.GetAttr("allowed_strategies")); configured != nil {
			strategies = *configured
		}
		request.SetAllowedStrategies(
			internalSchema.ToEnumSlice[management.OrganizationTemplateAllowedStrategyEnum](strategies...),
		)
	}

	if data.HasChange("admin_roles_assignment") {
		roles := []string{}
		if configured := value.Strings(rawConfig.GetAttr("admin_roles_assignment")); configured != nil {
			roles = *configured
		}
		request.SetAdminRolesAssignment(roles)
	}

	// The API replaces a nested object as a whole, so the block is always sent complete.
	if data.HasChange("use_for_organization_discovery") {
		request.SetUseForOrganizationDiscovery(
			expandUseForOrganizationDiscovery(rawConfig.GetAttr("use_for_organization_discovery")),
		)
	}

	if data.HasChange("third_party_client_access") {
		request.SetThirdPartyClientAccess(expandThirdPartyClientAccess(rawConfig.GetAttr("third_party_client_access")))
	}

	return request
}

func expandUseForOrganizationDiscovery(config cty.Value) *management.OrganizationTemplateUseForOrganizationDiscovery {
	var discovery *management.OrganizationTemplateUseForOrganizationDiscovery

	// An optional block that is not set is an empty list, so nothing is expanded. A null value is handled the same way.
	if config.IsNull() {
		return nil
	}

	config.ForEachElement(func(_ cty.Value, block cty.Value) (stop bool) {
		discovery = &management.OrganizationTemplateUseForOrganizationDiscovery{
			DefaultValue: block.GetAttr("default_value").True(),
		}

		// The API requires the key, and it accepts an empty list, so an empty list is sent as it is.
		allowedValues := []bool{}
		for _, allowedValue := range block.GetAttr("allowed_values").AsValueSlice() {
			allowedValues = append(allowedValues, allowedValue.True())
		}
		discovery.SetAllowedValues(allowedValues)

		return stop
	})

	return discovery
}

func expandThirdPartyClientAccess(config cty.Value) *management.OrganizationTemplateThirdPartyClientAccess {
	var access *management.OrganizationTemplateThirdPartyClientAccess

	// An optional block that is not set is an empty list, so nothing is expanded. A null value is handled the same way.
	if config.IsNull() {
		return nil
	}

	config.ForEachElement(func(_ cty.Value, block cty.Value) (stop bool) {
		access = &management.OrganizationTemplateThirdPartyClientAccess{
			DefaultValue: management.OrganizationTemplateThirdPartyClientAccessDefaultValueEnum(
				block.GetAttr("default_value").AsString(),
			),
		}

		access.AllowedValues = internalSchema.ToEnumSlice[management.OrganizationTemplateThirdPartyClientAccessEnum](
			*value.Strings(block.GetAttr("allowed_values"))...,
		)

		return stop
	})

	return access
}
