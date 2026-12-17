package connection

import (
	"testing"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func flattenedProfile(t *testing.T, profile *management.GetConnectionProfileResponseContent) *schema.ResourceData {
	t.Helper()

	data := schema.TestResourceDataRaw(t, NewConnectionProfileResource().Schema, map[string]interface{}{})
	require.NoError(t, flattenConnectionProfile(data, profile))

	return data
}

func remoteScim(defaultExpiry, maxAllowedExpiry *int) *management.ConnectionProfileProvisioningSCIM {
	tokens := &management.ConnectionProfileProvisioningSCIMTokens{
		Scopes: []management.ConnectionProfileProvisioningSCIMTokenScopeEnum{"get:users", "post:users"},
	}
	if defaultExpiry != nil {
		tokens.DefaultExpiry = &defaultExpiry
	}
	if maxAllowedExpiry != nil {
		tokens.MaxAllowedExpiry = &maxAllowedExpiry
	}

	return &management.ConnectionProfileProvisioningSCIM{Tokens: tokens}
}

func TestFlattenConnectionProfileProvisioning(t *testing.T) {
	t.Run("it flattens scim with the expiries", func(t *testing.T) {
		defaultExpiry, maxAllowedExpiry := 900, 3600

		profile := remoteProfile()
		profile.Provisioning = &management.ConnectionProfileProvisioning{SCIM: remoteScim(&defaultExpiry, &maxAllowedExpiry)}

		data := flattenedProfile(t, profile)

		assert.Equal(t, 1, data.Get("provisioning.#"))
		assert.Equal(t, 1, data.Get("provisioning.0.scim.#"))
		assert.Equal(t, 0, data.Get("provisioning.0.google_workspace.#"))
		assert.ElementsMatch(t,
			[]interface{}{"get:users", "post:users"},
			data.Get("provisioning.0.scim.0.tokens.0.scopes").(*schema.Set).List(),
		)
		assert.Equal(t, 900, data.Get("provisioning.0.scim.0.tokens.0.default_expiry"))
		assert.Equal(t, 3600, data.Get("provisioning.0.scim.0.tokens.0.max_allowed_expiry"))
	})

	t.Run("it flattens an expiry that is null as zero", func(t *testing.T) {
		profile := remoteProfile()
		profile.Provisioning = &management.ConnectionProfileProvisioning{SCIM: remoteScim(nil, nil)}

		data := flattenedProfile(t, profile)

		// The SDK stores 0 for an integer of a block that is not set. The API minimum is 900, so 0 is not a valid value.
		assert.Equal(t, 0, data.Get("provisioning.0.scim.0.tokens.0.default_expiry"))
		assert.Equal(t, 0, data.Get("provisioning.0.scim.0.tokens.0.max_allowed_expiry"))
	})

	t.Run("it flattens google_workspace only", func(t *testing.T) {
		profile := remoteProfile()
		profile.Provisioning = &management.ConnectionProfileProvisioning{
			GoogleWorkspace: &management.ConnectionProfileProvisioningGoogleWorkspace{SyncUsers: true},
		}

		data := flattenedProfile(t, profile)

		assert.Equal(t, 0, data.Get("provisioning.0.scim.#"))
		assert.Equal(t, 1, data.Get("provisioning.0.google_workspace.#"))
		assert.Equal(t, true, data.Get("provisioning.0.google_workspace.0.sync_users"))
	})

	t.Run("it flattens scim and google_workspace", func(t *testing.T) {
		profile := remoteProfile()
		profile.Provisioning = &management.ConnectionProfileProvisioning{
			SCIM:            remoteScim(nil, nil),
			GoogleWorkspace: &management.ConnectionProfileProvisioningGoogleWorkspace{SyncUsers: false},
		}

		data := flattenedProfile(t, profile)

		assert.Equal(t, 1, data.Get("provisioning.0.scim.#"))
		assert.Equal(t, 1, data.Get("provisioning.0.google_workspace.#"))
		assert.Equal(t, false, data.Get("provisioning.0.google_workspace.0.sync_users"))
	})

	t.Run("it flattens an empty provisioning object as a block", func(t *testing.T) {
		profile := remoteProfile()
		profile.Provisioning = &management.ConnectionProfileProvisioning{}

		data := flattenedProfile(t, profile)

		assert.Equal(t, 1, data.Get("provisioning.#"))
		assert.Equal(t, 0, data.Get("provisioning.0.scim.#"))
		assert.Equal(t, 0, data.Get("provisioning.0.google_workspace.#"))
	})

	t.Run("it flattens no block when the API returns no provisioning", func(t *testing.T) {
		data := flattenedProfile(t, remoteProfile())

		assert.Equal(t, 0, data.Get("provisioning.#"))
	})
}

func TestFlattenConnectionProfileDomainAliasesConfig(t *testing.T) {
	t.Run("it flattens the block", func(t *testing.T) {
		profile := remoteProfile()
		profile.DomainAliasesConfig = &management.ConnectionProfileDomainAliasesConfig{
			DomainVerification: management.ConnectionProfileDomainAliasesConfigDomainVerificationEnumRequired,
		}

		data := flattenedProfile(t, profile)

		assert.Equal(t, 1, data.Get("domain_aliases_config.#"))
		assert.Equal(t, "required", data.Get("domain_aliases_config.0.domain_verification"))
	})

	t.Run("it flattens no block when the API returns none", func(t *testing.T) {
		data := flattenedProfile(t, remoteProfile())

		assert.Equal(t, 0, data.Get("domain_aliases_config.#"))
	})
}

func TestFlattenConnectionProfileStrategyOverrideProvisioning(t *testing.T) {
	t.Run("it flattens the provisioning of a strategy override", func(t *testing.T) {
		profile := remoteProfile()
		profile.StrategyOverrides = &management.ConnectionProfileStrategyOverrides{
			Okta: &management.ConnectionProfileStrategyOverride{
				Provisioning: &management.ConnectionProfileStrategyOverridesProvisioning{
					GoogleWorkspace: &management.ConnectionProfileProvisioningGoogleWorkspace{SyncUsers: true},
				},
			},
		}

		data := flattenedProfile(t, profile)

		assert.Equal(t, 1, data.Get("strategy_overrides.0.okta.#"))
		assert.Equal(t, 1, data.Get("strategy_overrides.0.okta.0.provisioning.#"))
		assert.Equal(t, true, data.Get("strategy_overrides.0.okta.0.provisioning.0.google_workspace.0.sync_users"))
		assert.Equal(t, 0, data.Get("strategy_overrides.0.waad.#"))
	})

	t.Run("it flattens scim of a strategy override", func(t *testing.T) {
		profile := remoteProfile()
		profile.StrategyOverrides = &management.ConnectionProfileStrategyOverrides{
			Waad: &management.ConnectionProfileStrategyOverride{
				Provisioning: &management.ConnectionProfileStrategyOverridesProvisioning{SCIM: remoteScim(nil, nil)},
			},
		}

		data := flattenedProfile(t, profile)

		assert.ElementsMatch(t,
			[]interface{}{"get:users", "post:users"},
			data.Get("strategy_overrides.0.waad.0.provisioning.0.scim.0.tokens.0.scopes").(*schema.Set).List(),
		)
	})
}

func TestIsEmptyStrategyOverride(t *testing.T) {
	t.Run("an override without any setting is empty", func(t *testing.T) {
		assert.True(t, isEmptyStrategyOverride(management.ConnectionProfileStrategyOverride{}))
	})

	t.Run("an override with only provisioning is not empty", func(t *testing.T) {
		override := management.ConnectionProfileStrategyOverride{
			Provisioning: &management.ConnectionProfileStrategyOverridesProvisioning{},
		}

		assert.False(t, isEmptyStrategyOverride(override))
	})

	t.Run("an override with enabled features is not empty", func(t *testing.T) {
		features := management.ConnectionProfileStrategyOverridesEnabledFeatures{management.EnabledFeaturesEnumSCIM}
		override := management.ConnectionProfileStrategyOverride{EnabledFeatures: &features}

		assert.False(t, isEmptyStrategyOverride(override))
	})
}
