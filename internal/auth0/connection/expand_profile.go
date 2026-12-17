package connection

import (
	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
	"github.com/auth0/terraform-provider-auth0/internal/value"
)

func expandConnectionProfile(data *schema.ResourceData) *management.CreateConnectionProfileRequestContent {
	config := data.GetRawConfig()

	profile := &management.CreateConnectionProfileRequestContent{
		Name: *value.String(config.GetAttr("name")),
	}

	// Expand organization.
	config.GetAttr("organization").ForEachElement(func(_ cty.Value, orgCfg cty.Value) (stop bool) {
		org := &management.ConnectionProfileOrganization{}

		if showAsButton := value.String(orgCfg.GetAttr("show_as_button")); showAsButton != nil && *showAsButton != "" {
			v := management.ConnectionProfileOrganizationShowAsButtonEnum(*showAsButton)
			org.SetShowAsButton(&v)
		}

		if assignMembership := value.String(orgCfg.GetAttr("assign_membership_on_login")); assignMembership != nil && *assignMembership != "" {
			v := management.ConnectionProfileOrganizationAssignMembershipOnLoginEnum(*assignMembership)
			org.SetAssignMembershipOnLogin(&v)
		}

		profile.Organization = org
		return stop
	})

	// Expand connection_name_prefix_template.
	profile.ConnectionNamePrefixTemplate = value.String(config.GetAttr("connection_name_prefix_template"))

	// Expand enabled_features.
	if features := value.Strings(config.GetAttr("enabled_features")); features != nil && len(*features) > 0 {
		enabledFeatures := make(management.ConnectionProfileEnabledFeatures, 0)
		for _, f := range *features {
			if f != "" {
				enabledFeatures = append(enabledFeatures, management.EnabledFeaturesEnum(f))
			}
		}
		profile.EnabledFeatures = &enabledFeatures
	}

	// Expand connection_config.
	config.GetAttr("connection_config").ForEachElement(func(_ cty.Value, _ cty.Value) (stop bool) {
		profile.ConnectionConfig = &management.ConnectionProfileConfig{}
		return stop
	})

	// Expand strategy_overrides.
	config.GetAttr("strategy_overrides").ForEachElement(func(_ cty.Value, overridesCfg cty.Value) (stop bool) {
		overrides := &management.ConnectionProfileStrategyOverrides{}

		// Pingfederate.
		overridesCfg.GetAttr("pingfederate").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Pingfederate = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Ad.
		overridesCfg.GetAttr("ad").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Ad = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Adfs.
		overridesCfg.GetAttr("adfs").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Adfs = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Waad.
		overridesCfg.GetAttr("waad").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Waad = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// GoogleApps.
		overridesCfg.GetAttr("google_apps").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.GoogleApps = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Okta.
		overridesCfg.GetAttr("okta").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Okta = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Oidc.
		overridesCfg.GetAttr("oidc").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Oidc = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Samlp.
		overridesCfg.GetAttr("samlp").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Samlp = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		profile.StrategyOverrides = overrides
		return stop
	})

	// Expand cross_app_access_resource_app.
	if resourceApp, ok := expandConnectionProfileCrossAppAccessResourceApp(config); ok {
		profile.CrossAppAccessResourceApp = resourceApp
	}

	profile.Provisioning = expandConnectionProfileProvisioning(config.GetAttr("provisioning"))
	profile.DomainAliasesConfig = expandConnectionProfileDomainAliasesConfig(config.GetAttr("domain_aliases_config"))

	return profile
}

func expandConnectionProfileForUpdate(data *schema.ResourceData) *management.UpdateConnectionProfileRequestContent {
	config := data.GetRawConfig()

	profile := &management.UpdateConnectionProfileRequestContent{
		Name: value.String(config.GetAttr("name")),
	}

	// Expand organization.
	config.GetAttr("organization").ForEachElement(func(_ cty.Value, orgCfg cty.Value) (stop bool) {
		org := &management.ConnectionProfileOrganization{}

		if showAsButton := value.String(orgCfg.GetAttr("show_as_button")); showAsButton != nil && *showAsButton != "" {
			v := management.ConnectionProfileOrganizationShowAsButtonEnum(*showAsButton)
			org.SetShowAsButton(&v)
		}

		if assignMembership := value.String(orgCfg.GetAttr("assign_membership_on_login")); assignMembership != nil && *assignMembership != "" {
			v := management.ConnectionProfileOrganizationAssignMembershipOnLoginEnum(*assignMembership)
			org.SetAssignMembershipOnLogin(&v)
		}

		profile.Organization = org
		return stop
	})

	// Expand connection_name_prefix_template.
	profile.ConnectionNamePrefixTemplate = value.String(config.GetAttr("connection_name_prefix_template"))

	// Expand enabled_features.
	if features := value.Strings(config.GetAttr("enabled_features")); features != nil && len(*features) > 0 {
		enabledFeatures := make(management.ConnectionProfileEnabledFeatures, 0)
		for _, f := range *features {
			if f != "" {
				enabledFeatures = append(enabledFeatures, management.EnabledFeaturesEnum(f))
			}
		}
		profile.EnabledFeatures = &enabledFeatures
	}

	// Expand connection_config.
	config.GetAttr("connection_config").ForEachElement(func(_ cty.Value, _ cty.Value) (stop bool) {
		profile.ConnectionConfig = &management.ConnectionProfileConfig{}
		return stop
	})

	// Expand strategy_overrides.
	config.GetAttr("strategy_overrides").ForEachElement(func(_ cty.Value, overridesCfg cty.Value) (stop bool) {
		overrides := &management.ConnectionProfileStrategyOverrides{}

		// Pingfederate.
		overridesCfg.GetAttr("pingfederate").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Pingfederate = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Ad.
		overridesCfg.GetAttr("ad").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Ad = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Adfs.
		overridesCfg.GetAttr("adfs").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Adfs = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Waad.
		overridesCfg.GetAttr("waad").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Waad = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// GoogleApps.
		overridesCfg.GetAttr("google_apps").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.GoogleApps = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Okta.
		overridesCfg.GetAttr("okta").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Okta = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Oidc.
		overridesCfg.GetAttr("oidc").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Oidc = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		// Samlp.
		overridesCfg.GetAttr("samlp").ForEachElement(func(_ cty.Value, elem cty.Value) (stop bool) {
			overrides.Samlp = expandConnectionProfileStrategyOverride(elem)
			return stop
		})

		profile.StrategyOverrides = overrides
		return stop
	})

	// Expand cross_app_access_resource_app. Removing the block from config must explicitly null
	// it out: the update PATCH is a partial merge, so an omitted field leaves the prior value intact.
	if resourceApp, ok := expandConnectionProfileCrossAppAccessResourceApp(config); ok {
		profile.CrossAppAccessResourceApp = resourceApp
	} else {
		profile.SetCrossAppAccessResourceApp(nil)
	}

	// The API replaces provisioning as a whole, so it is sent with all its parts, and only when it
	// changed. Provisioning is Computed, so a block that is not in the configuration keeps its
	// remote value and nothing is sent for it.
	if data.HasChange("provisioning") {
		profile.Provisioning = expandConnectionProfileProvisioning(config.GetAttr("provisioning"))
	}

	// The API rejects the key with a 403 when the tenant has no access to it, even as null. So it is
	// sent only when the block changed. A removed block sends null.
	if data.HasChange("domain_aliases_config") {
		profile.SetDomainAliasesConfig(expandConnectionProfileDomainAliasesConfig(config.GetAttr("domain_aliases_config")))
	}

	return profile
}

func expandConnectionProfileStrategyOverride(elem cty.Value) *management.ConnectionProfileStrategyOverride {
	override := &management.ConnectionProfileStrategyOverride{}

	// Expand enabled_features.
	if features := value.Strings(elem.GetAttr("enabled_features")); features != nil && len(*features) > 0 {
		enabledFeatures := make(management.ConnectionProfileStrategyOverridesEnabledFeatures, 0)
		for _, f := range *features {
			if f != "" {
				enabledFeatures = append(enabledFeatures, management.EnabledFeaturesEnum(f))
			}
		}
		if len(enabledFeatures) > 0 {
			override.SetEnabledFeatures(&enabledFeatures)
		}
	}

	override.Provisioning = expandStrategyOverrideProvisioning(elem.GetAttr("provisioning"))

	// Expand connection_config.
	elem.GetAttr("connection_config").ForEachElement(func(_ cty.Value, _ cty.Value) (stop bool) {
		override.SetConnectionConfig(&management.ConnectionProfileStrategyOverridesConnectionConfig{})
		return stop
	})

	return override
}

// expandConnectionProfileCrossAppAccessResourceApp builds the cross_app_access_resource_app block
// from raw config. The returned bool reports whether the block is present in config at all, so
// callers can distinguish "block omitted" from "block present" (the latter always yields a non-nil
// result, since the API requires `status.default_value` whenever the block itself is set).
func expandConnectionProfileCrossAppAccessResourceApp(config cty.Value) (*management.ConnectionProfileCrossAppAccessResourceApp, bool) {
	var resourceApp *management.ConnectionProfileCrossAppAccessResourceApp

	config.GetAttr("cross_app_access_resource_app").ForEachElement(func(_ cty.Value, appCfg cty.Value) (stop bool) {
		resourceApp = &management.ConnectionProfileCrossAppAccessResourceApp{}

		appCfg.GetAttr("status").ForEachElement(func(_ cty.Value, statusCfg cty.Value) (stop bool) {
			status := &management.ConnectionProfileCrossAppAccessResourceAppStatus{}

			if defaultValue := value.String(statusCfg.GetAttr("default_value")); defaultValue != nil {
				status.DefaultValue = management.ConnectionProfileCrossAppAccessResourceAppStatusDefaultValueEnum(*defaultValue)
			}

			// The API rejects an explicit `"allowed_values": null` ("Expected type array but found
			// type null"), so an absent value must omit the key entirely rather than null it out.
			if allowedValues := value.Strings(statusCfg.GetAttr("allowed_values")); allowedValues != nil && len(*allowedValues) > 0 {
				enumValues := make(management.ConnectionProfileCrossAppAccessResourceAppStatusAllowedValuesEnum, len(*allowedValues))
				for i, v := range *allowedValues {
					enumValues[i] = management.ConnectionProfileCrossAppAccessResourceAppStatusValueEnum(v)
				}
				status.SetAllowedValues(&enumValues)
			}

			resourceApp.Status = status
			return stop
		})

		return stop
	})

	return resourceApp, resourceApp != nil
}

func expandConnectionProfileProvisioning(list cty.Value) *management.ConnectionProfileProvisioning {
	scim, googleWorkspace, ok := expandProvisioningParts(list)
	if !ok {
		return nil
	}

	return &management.ConnectionProfileProvisioning{SCIM: scim, GoogleWorkspace: googleWorkspace}
}

func expandStrategyOverrideProvisioning(list cty.Value) *management.ConnectionProfileStrategyOverridesProvisioning {
	scim, googleWorkspace, ok := expandProvisioningParts(list)
	if !ok {
		return nil
	}

	return &management.ConnectionProfileStrategyOverridesProvisioning{SCIM: scim, GoogleWorkspace: googleWorkspace}
}

// expandProvisioningParts reads the sub-blocks of a provisioning block. It returns nil for the
// parts that are not in the configuration, and false when there is no provisioning block at all.
func expandProvisioningParts(list cty.Value) (
	*management.ConnectionProfileProvisioningSCIM,
	*management.ConnectionProfileProvisioningGoogleWorkspace,
	bool,
) {
	block := value.FirstBlock(list)
	if !value.IsSet(block) {
		return nil, nil, false
	}

	var (
		scim            *management.ConnectionProfileProvisioningSCIM
		googleWorkspace *management.ConnectionProfileProvisioningGoogleWorkspace
	)

	if scimBlock := value.FirstBlock(block.GetAttr("scim")); value.IsSet(scimBlock) {
		tokensBlock := value.FirstBlock(scimBlock.GetAttr("tokens"))

		tokens := &management.ConnectionProfileProvisioningSCIMTokens{
			Scopes: internalSchema.ToEnumSlice[management.ConnectionProfileProvisioningSCIMTokenScopeEnum](
				value.SortedStrings(tokensBlock.GetAttr("scopes"))...,
			),
		}

		if defaultExpiry := value.Int(tokensBlock.GetAttr("default_expiry")); defaultExpiry != nil {
			tokens.DefaultExpiry = &defaultExpiry
		}
		if maxAllowedExpiry := value.Int(tokensBlock.GetAttr("max_allowed_expiry")); maxAllowedExpiry != nil {
			tokens.MaxAllowedExpiry = &maxAllowedExpiry
		}

		scim = &management.ConnectionProfileProvisioningSCIM{Tokens: tokens}
	}

	if googleWorkspaceBlock := value.FirstBlock(block.GetAttr("google_workspace")); value.IsSet(googleWorkspaceBlock) {
		googleWorkspace = &management.ConnectionProfileProvisioningGoogleWorkspace{
			SyncUsers: googleWorkspaceBlock.GetAttr("sync_users").True(),
		}
	}

	return scim, googleWorkspace, true
}

func expandConnectionProfileDomainAliasesConfig(list cty.Value) *management.ConnectionProfileDomainAliasesConfig {
	block := value.FirstBlock(list)
	if !value.IsSet(block) {
		return nil
	}

	return &management.ConnectionProfileDomainAliasesConfig{
		DomainVerification: management.ConnectionProfileDomainAliasesConfigDomainVerificationEnum(
			block.GetAttr("domain_verification").AsString(),
		),
	}
}
