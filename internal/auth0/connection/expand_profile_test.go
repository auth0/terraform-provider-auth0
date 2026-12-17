package connection

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func profileImpliedType() cty.Type {
	return schema.InternalMap(NewConnectionProfileResource().Schema).CoreConfigSchema().ImpliedType()
}

// profileZeroValue returns the value of a block or attribute that the configuration does not set.
// A block that is not set is an empty list, and an attribute that is not set is null.
func profileZeroValue(attributeType cty.Type) cty.Value {
	if attributeType.IsListType() && attributeType.ElementType().IsObjectType() {
		return cty.ListValEmpty(attributeType.ElementType())
	}

	return cty.NullVal(attributeType)
}

// profileObject builds an object of the given type. The attributes that are not in values are not set.
func profileObject(t *testing.T, objectType cty.Type, values map[string]cty.Value) cty.Value {
	t.Helper()

	attributes := make(map[string]cty.Value, len(objectType.AttributeTypes()))
	for name, attributeType := range objectType.AttributeTypes() {
		attributes[name] = profileZeroValue(attributeType)
	}

	for name, attribute := range values {
		require.Contains(t, attributes, name)
		attributes[name] = attribute
	}

	return cty.ObjectVal(attributes)
}

// profileConfig builds the raw configuration of the resource.
func profileConfig(t *testing.T, values map[string]cty.Value) cty.Value {
	t.Helper()

	config := map[string]cty.Value{"name": cty.StringVal("profile")}
	for name, attribute := range values {
		config[name] = attribute
	}

	return profileObject(t, profileImpliedType(), config)
}

// profileScim builds a scim block. A nil expiry is not set.
func profileScim(t *testing.T, scopes []string, defaultExpiry, maxAllowedExpiry *int64) cty.Value {
	t.Helper()

	scimType := profileImpliedType().AttributeType("provisioning").ElementType().AttributeType("scim").ElementType()
	tokensType := scimType.AttributeType("tokens").ElementType()

	scopeValues := make([]cty.Value, len(scopes))
	for i, scope := range scopes {
		scopeValues[i] = cty.StringVal(scope)
	}

	tokens := map[string]cty.Value{"scopes": cty.SetVal(scopeValues)}
	if defaultExpiry != nil {
		tokens["default_expiry"] = cty.NumberIntVal(*defaultExpiry)
	}
	if maxAllowedExpiry != nil {
		tokens["max_allowed_expiry"] = cty.NumberIntVal(*maxAllowedExpiry)
	}

	return cty.ListVal([]cty.Value{profileObject(t, scimType, map[string]cty.Value{
		"tokens": cty.ListVal([]cty.Value{profileObject(t, tokensType, tokens)}),
	})})
}

func profileGoogleWorkspace(t *testing.T, syncUsers bool) cty.Value {
	t.Helper()

	googleWorkspaceType := profileImpliedType().
		AttributeType("provisioning").ElementType().AttributeType("google_workspace").ElementType()

	return cty.ListVal([]cty.Value{profileObject(t, googleWorkspaceType, map[string]cty.Value{
		"sync_users": cty.BoolVal(syncUsers),
	})})
}

// profileProvisioning builds a provisioning block. A cty.NilVal part is not set.
func profileProvisioning(t *testing.T, scim, googleWorkspace cty.Value) cty.Value {
	t.Helper()

	provisioningType := profileImpliedType().AttributeType("provisioning").ElementType()

	parts := map[string]cty.Value{}
	if scim != cty.NilVal {
		parts["scim"] = scim
	}
	if googleWorkspace != cty.NilVal {
		parts["google_workspace"] = googleWorkspace
	}

	return cty.ListVal([]cty.Value{profileObject(t, provisioningType, parts)})
}

func profileDomainAliasesConfig(t *testing.T, domainVerification string) cty.Value {
	t.Helper()

	domainAliasesConfigType := profileImpliedType().AttributeType("domain_aliases_config").ElementType()

	return cty.ListVal([]cty.Value{profileObject(t, domainAliasesConfigType, map[string]cty.Value{
		"domain_verification": cty.StringVal(domainVerification),
	})})
}

// profileStrategyOverrides builds a strategy_overrides block that sets the provisioning of one strategy.
func profileStrategyOverrides(t *testing.T, strategy string, provisioning cty.Value) cty.Value {
	t.Helper()

	overridesType := profileImpliedType().AttributeType("strategy_overrides").ElementType()
	overrideType := overridesType.AttributeType(strategy).ElementType()

	override := profileObject(t, overrideType, map[string]cty.Value{"provisioning": provisioning})

	return cty.ListVal([]cty.Value{profileObject(t, overridesType, map[string]cty.Value{
		strategy: cty.ListVal([]cty.Value{override}),
	})})
}

// profileData builds the data of an apply: the state holds the remote profile (none for a create)
// and the plan holds the changes that the configuration makes.
func profileData(t *testing.T, remote *management.GetConnectionProfileResponseContent, config cty.Value) *schema.ResourceData {
	t.Helper()

	sm := schema.InternalMap(NewConnectionProfileResource().Schema)

	var state *terraform.InstanceState
	if remote != nil {
		stateData := schema.TestResourceDataRaw(t, NewConnectionProfileResource().Schema, map[string]interface{}{})
		require.NoError(t, flattenConnectionProfile(stateData, remote))
		stateData.SetId("cop_test")
		state = stateData.State()
	}

	diff, err := sm.Diff(
		context.Background(),
		state,
		terraform.NewResourceConfigShimmed(config, sm.CoreConfigSchema()),
		nil,
		nil,
		true,
	)
	require.NoError(t, err)

	if diff == nil {
		diff = &terraform.InstanceDiff{}
	}
	diff.RawConfig = config

	data, err := sm.Data(state, diff)
	require.NoError(t, err)

	return data
}

func profileRequestBody(t *testing.T, request interface{}) map[string]interface{} {
	t.Helper()

	raw, err := json.Marshal(request)
	require.NoError(t, err)

	body := map[string]interface{}{}
	require.NoError(t, json.Unmarshal(raw, &body))

	return body
}

func TestExpandConnectionProfileProvisioning(t *testing.T) {
	expand := func(t *testing.T, provisioning cty.Value) map[string]interface{} {
		t.Helper()

		data := profileData(t, nil, profileConfig(t, map[string]cty.Value{"provisioning": provisioning}))

		return profileRequestBody(t, expandConnectionProfile(data))
	}

	scopes := []string{"post:users", "get:users"}
	defaultExpiry := int64(900)
	maxAllowedExpiry := int64(3600)

	t.Run("it sends nothing when the block is not set", func(t *testing.T) {
		data := profileData(t, nil, profileConfig(t, nil))

		assert.NotContains(t, profileRequestBody(t, expandConnectionProfile(data)), "provisioning")
	})

	t.Run("it sends scim with the scopes in a stable order", func(t *testing.T) {
		body := expand(t, profileProvisioning(t, profileScim(t, scopes, nil, nil), cty.NilVal))

		assert.Equal(t, map[string]interface{}{
			"scim": map[string]interface{}{
				"tokens": map[string]interface{}{"scopes": []interface{}{"get:users", "post:users"}},
			},
		}, body["provisioning"])
	})

	t.Run("it sends the expiries that are set", func(t *testing.T) {
		body := expand(t, profileProvisioning(t, profileScim(t, scopes, &defaultExpiry, &maxAllowedExpiry), cty.NilVal))

		tokens := body["provisioning"].(map[string]interface{})["scim"].(map[string]interface{})["tokens"].(map[string]interface{})
		assert.EqualValues(t, 900, tokens["default_expiry"])
		assert.EqualValues(t, 3600, tokens["max_allowed_expiry"])
	})

	t.Run("it does not send an expiry that is not set", func(t *testing.T) {
		body := expand(t, profileProvisioning(t, profileScim(t, scopes, &defaultExpiry, nil), cty.NilVal))

		tokens := body["provisioning"].(map[string]interface{})["scim"].(map[string]interface{})["tokens"].(map[string]interface{})
		assert.EqualValues(t, 900, tokens["default_expiry"])
		assert.NotContains(t, tokens, "max_allowed_expiry")
	})

	t.Run("it sends google_workspace only", func(t *testing.T) {
		body := expand(t, profileProvisioning(t, cty.NilVal, profileGoogleWorkspace(t, true)))

		assert.Equal(t, map[string]interface{}{
			"google_workspace": map[string]interface{}{"sync_users": true},
		}, body["provisioning"])
	})

	t.Run("it sends sync_users false", func(t *testing.T) {
		body := expand(t, profileProvisioning(t, cty.NilVal, profileGoogleWorkspace(t, false)))

		assert.Equal(t, map[string]interface{}{
			"google_workspace": map[string]interface{}{"sync_users": false},
		}, body["provisioning"])
	})

	t.Run("it sends scim and google_workspace", func(t *testing.T) {
		body := expand(t, profileProvisioning(t, profileScim(t, scopes, nil, nil), profileGoogleWorkspace(t, true)))

		provisioning := body["provisioning"].(map[string]interface{})
		assert.Contains(t, provisioning, "scim")
		assert.Contains(t, provisioning, "google_workspace")
	})
}

func TestExpandConnectionProfileStrategyOverrideProvisioning(t *testing.T) {
	t.Run("it sends the provisioning of a strategy override", func(t *testing.T) {
		overrides := profileStrategyOverrides(t, "okta", profileProvisioning(t, cty.NilVal, profileGoogleWorkspace(t, true)))
		data := profileData(t, nil, profileConfig(t, map[string]cty.Value{"strategy_overrides": overrides}))

		body := profileRequestBody(t, expandConnectionProfile(data))

		assert.Equal(t, map[string]interface{}{
			"okta": map[string]interface{}{
				"provisioning": map[string]interface{}{
					"google_workspace": map[string]interface{}{"sync_users": true},
				},
			},
		}, body["strategy_overrides"])
	})

	t.Run("it sends scim for a strategy override", func(t *testing.T) {
		scim := profileScim(t, []string{"get:users"}, nil, nil)
		overrides := profileStrategyOverrides(t, "waad", profileProvisioning(t, scim, cty.NilVal))
		data := profileData(t, nil, profileConfig(t, map[string]cty.Value{"strategy_overrides": overrides}))

		body := profileRequestBody(t, expandConnectionProfile(data))

		waad := body["strategy_overrides"].(map[string]interface{})["waad"].(map[string]interface{})
		assert.Equal(t, map[string]interface{}{
			"scim": map[string]interface{}{
				"tokens": map[string]interface{}{"scopes": []interface{}{"get:users"}},
			},
		}, waad["provisioning"])
	})
}

func TestExpandConnectionProfileDomainAliasesConfig(t *testing.T) {
	t.Run("it sends the block on create", func(t *testing.T) {
		data := profileData(t, nil, profileConfig(t, map[string]cty.Value{
			"domain_aliases_config": profileDomainAliasesConfig(t, "required"),
		}))

		body := profileRequestBody(t, expandConnectionProfile(data))

		assert.Equal(t, map[string]interface{}{"domain_verification": "required"}, body["domain_aliases_config"])
	})

	t.Run("it sends nothing on create when the block is not set", func(t *testing.T) {
		data := profileData(t, nil, profileConfig(t, nil))

		assert.NotContains(t, profileRequestBody(t, expandConnectionProfile(data)), "domain_aliases_config")
	})
}

func remoteProfile() *management.GetConnectionProfileResponseContent {
	name := "profile"
	prefix := "con-{org_id}-"

	return &management.GetConnectionProfileResponseContent{
		Name:                         &name,
		ConnectionNamePrefixTemplate: &prefix,
	}
}

func TestExpandConnectionProfileForUpdateDomainAliasesConfig(t *testing.T) {
	remoteWithDomainAliasesConfig := func() *management.GetConnectionProfileResponseContent {
		remote := remoteProfile()
		remote.DomainAliasesConfig = &management.ConnectionProfileDomainAliasesConfig{
			DomainVerification: management.ConnectionProfileDomainAliasesConfigDomainVerificationEnumOptional,
		}

		return remote
	}

	t.Run("it does not send an unchanged block", func(t *testing.T) {
		data := profileData(t, remoteWithDomainAliasesConfig(), profileConfig(t, map[string]cty.Value{
			"domain_aliases_config": profileDomainAliasesConfig(t, "optional"),
		}))

		assert.NotContains(t, profileRequestBody(t, expandConnectionProfileForUpdate(data)), "domain_aliases_config")
	})

	t.Run("it sends a block that was added", func(t *testing.T) {
		data := profileData(t, remoteProfile(), profileConfig(t, map[string]cty.Value{
			"domain_aliases_config": profileDomainAliasesConfig(t, "required"),
		}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		assert.Equal(t, map[string]interface{}{"domain_verification": "required"}, body["domain_aliases_config"])
	})

	t.Run("it sends a block that changed", func(t *testing.T) {
		data := profileData(t, remoteWithDomainAliasesConfig(), profileConfig(t, map[string]cty.Value{
			"domain_aliases_config": profileDomainAliasesConfig(t, "none"),
		}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		assert.Equal(t, map[string]interface{}{"domain_verification": "none"}, body["domain_aliases_config"])
	})

	t.Run("it sends null when the block was removed", func(t *testing.T) {
		data := profileData(t, remoteWithDomainAliasesConfig(), profileConfig(t, nil))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		require.Contains(t, body, "domain_aliases_config")
		assert.Nil(t, body["domain_aliases_config"])
	})

	t.Run("it does not send the key when the block was never set", func(t *testing.T) {
		data := profileData(t, remoteProfile(), profileConfig(t, nil))

		assert.NotContains(t, profileRequestBody(t, expandConnectionProfileForUpdate(data)), "domain_aliases_config")
	})
}

func TestExpandConnectionProfileForUpdateProvisioning(t *testing.T) {
	t.Run("it sends the provisioning that is set", func(t *testing.T) {
		scim := profileScim(t, []string{"get:users"}, nil, nil)
		data := profileData(t, remoteProfile(), profileConfig(t, map[string]cty.Value{
			"provisioning": profileProvisioning(t, scim, profileGoogleWorkspace(t, true)),
		}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		provisioning := body["provisioning"].(map[string]interface{})
		assert.Contains(t, provisioning, "scim")
		assert.Contains(t, provisioning, "google_workspace")
	})

	t.Run("it does not send the provisioning that is not set", func(t *testing.T) {
		data := profileData(t, remoteProfile(), profileConfig(t, nil))

		assert.NotContains(t, profileRequestBody(t, expandConnectionProfileForUpdate(data)), "provisioning")
	})

	t.Run("it sends the provisioning of a strategy override", func(t *testing.T) {
		overrides := profileStrategyOverrides(t, "google_apps", profileProvisioning(t, cty.NilVal, profileGoogleWorkspace(t, true)))
		data := profileData(t, remoteProfile(), profileConfig(t, map[string]cty.Value{"strategy_overrides": overrides}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		googleApps := body["strategy_overrides"].(map[string]interface{})["google-apps"].(map[string]interface{})
		assert.Equal(t, map[string]interface{}{
			"google_workspace": map[string]interface{}{"sync_users": true},
		}, googleApps["provisioning"])
	})
}

// profileStrategyOverrideFeatures builds a strategy_overrides block that only sets enabled_features of one strategy.
func profileStrategyOverrideFeatures(t *testing.T, strategy string, features ...string) cty.Value {
	t.Helper()

	overridesType := profileImpliedType().AttributeType("strategy_overrides").ElementType()
	overrideType := overridesType.AttributeType(strategy).ElementType()

	featureValues := make([]cty.Value, len(features))
	for i, feature := range features {
		featureValues[i] = cty.StringVal(feature)
	}

	override := profileObject(t, overrideType, map[string]cty.Value{"enabled_features": cty.ListVal(featureValues)})

	return cty.ListVal([]cty.Value{profileObject(t, overridesType, map[string]cty.Value{
		strategy: cty.ListVal([]cty.Value{override}),
	})})
}

func TestExpandConnectionProfileProvisioningExplicitZeroExpiry(t *testing.T) {
	zero := int64(0)
	data := profileData(t, nil, profileConfig(t, map[string]cty.Value{
		"provisioning": profileProvisioning(t, profileScim(t, []string{"get:users"}, &zero, &zero), cty.NilVal),
	}))

	body := profileRequestBody(t, expandConnectionProfile(data))

	// The API rejects an expiry of 0, so it is sent as it is and the user gets the error of the API.
	tokens := body["provisioning"].(map[string]interface{})["scim"].(map[string]interface{})["tokens"].(map[string]interface{})
	assert.EqualValues(t, 0, tokens["default_expiry"])
	assert.EqualValues(t, 0, tokens["max_allowed_expiry"])
}

func TestExpandConnectionProfileForUpdateProvisioningChange(t *testing.T) {
	remoteWithProvisioning := func() *management.GetConnectionProfileResponseContent {
		remote := remoteProfile()
		remote.Provisioning = &management.ConnectionProfileProvisioning{SCIM: remoteScim(nil, nil)}

		return remote
	}

	t.Run("it does not send provisioning that did not change", func(t *testing.T) {
		scim := profileScim(t, []string{"get:users", "post:users"}, nil, nil)
		data := profileData(t, remoteWithProvisioning(), profileConfig(t, map[string]cty.Value{
			"provisioning": profileProvisioning(t, scim, cty.NilVal),
		}))

		assert.NotContains(t, profileRequestBody(t, expandConnectionProfileForUpdate(data)), "provisioning")
	})

	t.Run("it sends the whole provisioning when the scopes changed", func(t *testing.T) {
		defaultExpiry := int64(900)
		scim := profileScim(t, []string{"get:users"}, &defaultExpiry, nil)
		data := profileData(t, remoteWithProvisioning(), profileConfig(t, map[string]cty.Value{
			"provisioning": profileProvisioning(t, scim, cty.NilVal),
		}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		assert.Equal(t, map[string]interface{}{
			"scim": map[string]interface{}{
				"tokens": map[string]interface{}{"scopes": []interface{}{"get:users"}, "default_expiry": float64(900)},
			},
		}, body["provisioning"])
	})

	t.Run("it sends the whole provisioning when only an expiry changed", func(t *testing.T) {
		maxAllowedExpiry := int64(3600)
		scim := profileScim(t, []string{"get:users", "post:users"}, nil, &maxAllowedExpiry)
		data := profileData(t, remoteWithProvisioning(), profileConfig(t, map[string]cty.Value{
			"provisioning": profileProvisioning(t, scim, cty.NilVal),
		}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		assert.Equal(t, map[string]interface{}{
			"scim": map[string]interface{}{
				"tokens": map[string]interface{}{
					"scopes":             []interface{}{"get:users", "post:users"},
					"max_allowed_expiry": float64(3600),
				},
			},
		}, body["provisioning"])
	})
}

func TestExpandConnectionProfileForUpdateRemovedOverrideProvisioning(t *testing.T) {
	remote := remoteProfile()
	features := management.ConnectionProfileStrategyOverridesEnabledFeatures{management.EnabledFeaturesEnumSCIM}
	override := &management.ConnectionProfileStrategyOverride{
		Provisioning: &management.ConnectionProfileStrategyOverridesProvisioning{
			GoogleWorkspace: &management.ConnectionProfileProvisioningGoogleWorkspace{SyncUsers: true},
		},
	}
	override.SetEnabledFeatures(&features)
	remote.StrategyOverrides = &management.ConnectionProfileStrategyOverrides{Okta: override}

	data := profileData(t, remote, profileConfig(t, map[string]cty.Value{
		"strategy_overrides": profileStrategyOverrideFeatures(t, "okta", "scim"),
	}))

	body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

	// The API replaces the override as a whole, so the override is sent without its provisioning.
	assert.Equal(t, map[string]interface{}{
		"okta": map[string]interface{}{"enabled_features": []interface{}{"scim"}},
	}, body["strategy_overrides"])
	assert.True(t, data.HasChange("strategy_overrides.0.okta.0.provisioning"))
}

func TestExpandConnectionProfileEmptyProvisioning(t *testing.T) {
	t.Run("it sends an empty provisioning block as an empty object", func(t *testing.T) {
		data := profileData(t, nil, profileConfig(t, map[string]cty.Value{
			"provisioning": profileProvisioning(t, cty.NilVal, cty.NilVal),
		}))

		body := profileRequestBody(t, expandConnectionProfile(data))

		assert.Equal(t, map[string]interface{}{}, body["provisioning"])
	})

	t.Run("it sends an empty provisioning block of a strategy override as an empty object", func(t *testing.T) {
		overrides := profileStrategyOverrides(t, "okta", profileProvisioning(t, cty.NilVal, cty.NilVal))
		data := profileData(t, nil, profileConfig(t, map[string]cty.Value{"strategy_overrides": overrides}))

		body := profileRequestBody(t, expandConnectionProfile(data))

		assert.Equal(t, map[string]interface{}{
			"okta": map[string]interface{}{"provisioning": map[string]interface{}{}},
		}, body["strategy_overrides"])
	})

	t.Run("it sends an empty provisioning block on update when the default was stored", func(t *testing.T) {
		remote := remoteProfile()
		remote.Provisioning = &management.ConnectionProfileProvisioning{SCIM: remoteScim(nil, nil)}
		data := profileData(t, remote, profileConfig(t, map[string]cty.Value{
			"provisioning": profileProvisioning(t, cty.NilVal, cty.NilVal),
		}))

		body := profileRequestBody(t, expandConnectionProfileForUpdate(data))

		assert.Equal(t, map[string]interface{}{}, body["provisioning"])
	})
}
