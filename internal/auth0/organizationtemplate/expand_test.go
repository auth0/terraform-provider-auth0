package organizationtemplate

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

const testTemplateID = "ort_test"

func stringSet(values ...string) cty.Value {
	if len(values) == 0 {
		return cty.SetValEmpty(cty.String)
	}

	elements := make([]cty.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, cty.StringVal(value))
	}

	return cty.SetVal(elements)
}

func discoveryBlock(defaultValue bool, allowedValues ...bool) cty.Value {
	allowed := cty.SetValEmpty(cty.Bool)

	if len(allowedValues) > 0 {
		elements := make([]cty.Value, 0, len(allowedValues))
		for _, allowedValue := range allowedValues {
			elements = append(elements, cty.BoolVal(allowedValue))
		}

		allowed = cty.SetVal(elements)
	}

	return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		"default_value":  cty.BoolVal(defaultValue),
		"allowed_values": allowed,
	})})
}

func thirdPartyBlock(defaultValue string, allowedValues ...string) cty.Value {
	return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		"default_value":  cty.StringVal(defaultValue),
		"allowed_values": stringSet(allowedValues...),
	})})
}

// rawConfig builds the configuration of the resource. Arguments that are not in values are null,
// like an argument that is not set in the configuration.
func rawConfig(t *testing.T, values map[string]cty.Value) cty.Value {
	t.Helper()

	impliedType := schema.InternalMap(NewResource().Schema).CoreConfigSchema().ImpliedType()

	attributes := make(map[string]cty.Value, len(impliedType.AttributeTypes()))
	for name, attributeType := range impliedType.AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}

	for name, value := range values {
		require.Contains(t, attributes, name)
		attributes[name] = value
	}

	return cty.ObjectVal(attributes)
}

// requiredConfig holds the arguments that every configuration must set.
func requiredConfig() map[string]cty.Value {
	return map[string]cty.Value{
		"name":                                cty.StringVal("template"),
		"organization_deletion_behavior":      cty.StringVal("allow"),
		"enforce_permission_ceiling":          cty.BoolVal(false),
		"enforce_self_assignment_restriction": cty.BoolVal(false),
	}
}

func requestJSON(t *testing.T, request interface{}) string {
	t.Helper()

	body, err := json.Marshal(request)
	require.NoError(t, err)

	return string(body)
}

func TestExpandOrganizationTemplateCreate(t *testing.T) {
	t.Run("it sends only the required arguments", func(t *testing.T) {
		request := expandOrganizationTemplateCreate(rawConfig(t, requiredConfig()))

		assert.JSONEq(t, `{
			"name": "template",
			"organization_deletion_behavior": "allow",
			"enforce_permission_ceiling": false,
			"enforce_self_assignment_restriction": false
		}`, requestJSON(t, request))
	})

	t.Run("it sends every argument", func(t *testing.T) {
		values := requiredConfig()
		values["is_default"] = cty.BoolVal(true)
		values["connection_deletion_behavior"] = cty.StringVal("allow_if_empty")
		values["connection_profile_id"] = cty.StringVal("cp_1")
		values["user_attribute_profile_id"] = cty.StringVal("uap_1")
		values["invitation_landing_client_id"] = cty.StringVal("client_1")
		values["allowed_strategies"] = stringSet("oidc")
		values["admin_roles_assignment"] = stringSet("rol_1")
		values["use_for_organization_discovery"] = discoveryBlock(true, true)
		values["third_party_client_access"] = thirdPartyBlock("block", "block")

		request := expandOrganizationTemplateCreate(rawConfig(t, values))

		assert.JSONEq(t, `{
			"name": "template",
			"is_default": true,
			"organization_deletion_behavior": "allow",
			"connection_deletion_behavior": "allow_if_empty",
			"enforce_permission_ceiling": false,
			"enforce_self_assignment_restriction": false,
			"connection_profile_id": "cp_1",
			"user_attribute_profile_id": "uap_1",
			"invitation_landing_client_id": "client_1",
			"allowed_strategies": ["oidc"],
			"admin_roles_assignment": ["rol_1"],
			"use_for_organization_discovery": {"default_value": true, "allowed_values": [true]},
			"third_party_client_access": {"default_value": "block", "allowed_values": ["block"]}
		}`, requestJSON(t, request))
	})

	t.Run("it sends an empty reference as it is", func(t *testing.T) {
		values := requiredConfig()
		values["connection_profile_id"] = cty.StringVal("")
		values["user_attribute_profile_id"] = cty.StringVal("")
		values["invitation_landing_client_id"] = cty.StringVal("")

		request := expandOrganizationTemplateCreate(rawConfig(t, values))

		assert.JSONEq(t, `{
			"name": "template",
			"organization_deletion_behavior": "allow",
			"enforce_permission_ceiling": false,
			"enforce_self_assignment_restriction": false,
			"connection_profile_id": "",
			"user_attribute_profile_id": "",
			"invitation_landing_client_id": ""
		}`, requestJSON(t, request))
	})

	t.Run("it sends both discovery values", func(t *testing.T) {
		values := requiredConfig()
		values["use_for_organization_discovery"] = discoveryBlock(false, true, false)

		request := expandOrganizationTemplateCreate(rawConfig(t, values))

		require.NotNil(t, request.UseForOrganizationDiscovery)
		assert.False(t, request.UseForOrganizationDiscovery.DefaultValue)
		assert.ElementsMatch(t, []bool{true, false}, request.UseForOrganizationDiscovery.AllowedValues)
	})

	t.Run("it sends an empty list of discovery values", func(t *testing.T) {
		values := requiredConfig()
		values["use_for_organization_discovery"] = discoveryBlock(false)

		request := expandOrganizationTemplateCreate(rawConfig(t, values))

		assert.Contains(t, requestJSON(t, request), `"use_for_organization_discovery":{"default_value":false,"allowed_values":[]}`)
	})
}

// remoteTemplate is the template that the state holds before an update.
func remoteTemplate() *management.OrganizationTemplate {
	organizationDeletionBehavior := management.OrganizationDeletionBehaviorEnumAllow
	connectionDeletionBehavior := management.ConnectionDeletionBehaviorEnumAllow
	isDefault := false
	enforce := false
	name := "template"
	connectionProfileID := "cp_1"
	userAttributeProfileID := "uap_1"
	invitationLandingClientID := "client_1"

	return &management.OrganizationTemplate{
		ID:                               &[]string{testTemplateID}[0],
		Name:                             &name,
		IsDefault:                        &isDefault,
		OrganizationDeletionBehavior:     &organizationDeletionBehavior,
		ConnectionDeletionBehavior:       &connectionDeletionBehavior,
		EnforcePermissionCeiling:         &enforce,
		EnforceSelfAssignmentRestriction: &enforce,
		ConnectionProfileID:              &connectionProfileID,
		UserAttributeProfileID:           &userAttributeProfileID,
		InvitationLandingClientID:        &invitationLandingClientID,
		AllowedStrategies:                []management.OrganizationTemplateAllowedStrategyEnum{"oidc", "samlp"},
		AdminRolesAssignment:             []string{"rol_1"},
		UseForOrganizationDiscovery: &management.OrganizationTemplateUseForOrganizationDiscovery{
			DefaultValue:  false,
			AllowedValues: []bool{false},
		},
		ThirdPartyClientAccess: &management.OrganizationTemplateThirdPartyClientAccess{
			DefaultValue:  management.OrganizationTemplateThirdPartyClientAccessDefaultValueEnumBlock,
			AllowedValues: []management.OrganizationTemplateThirdPartyClientAccessEnum{"block"},
		},
	}
}

// unchangedConfig is the configuration that matches remoteTemplate.
func unchangedConfig() map[string]cty.Value {
	values := requiredConfig()
	values["is_default"] = cty.BoolVal(false)
	values["connection_deletion_behavior"] = cty.StringVal("allow")
	values["connection_profile_id"] = cty.StringVal("cp_1")
	values["user_attribute_profile_id"] = cty.StringVal("uap_1")
	values["invitation_landing_client_id"] = cty.StringVal("client_1")
	values["allowed_strategies"] = stringSet("oidc", "samlp")
	values["admin_roles_assignment"] = stringSet("rol_1")
	values["use_for_organization_discovery"] = discoveryBlock(false, false)
	values["third_party_client_access"] = thirdPartyBlock("block", "block")

	return values
}

// updateData builds the data of an update: the state holds the remote template and the plan
// holds the changes that the configuration makes.
func updateData(t *testing.T, remote *management.OrganizationTemplate, config cty.Value) *schema.ResourceData {
	t.Helper()

	sm := schema.InternalMap(NewResource().Schema)

	stateData := schema.TestResourceDataRaw(t, NewResource().Schema, map[string]interface{}{})
	require.NoError(t, flattenOrganizationTemplate(stateData, remote))
	stateData.SetId(testTemplateID)
	state := stateData.State()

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

func TestExpandOrganizationTemplateUpdate(t *testing.T) {
	update := func(t *testing.T, changes map[string]cty.Value) string {
		t.Helper()

		values := unchangedConfig()
		for name, value := range changes {
			values[name] = value
		}

		data := updateData(t, remoteTemplate(), rawConfig(t, values))

		return requestJSON(t, expandOrganizationTemplateUpdate(data))
	}

	t.Run("it sends nothing when nothing changed", func(t *testing.T) {
		assert.JSONEq(t, `{}`, update(t, nil))
	})

	t.Run("it sends only the arguments that changed", func(t *testing.T) {
		body := update(t, map[string]cty.Value{
			"name":                           cty.StringVal("renamed"),
			"organization_deletion_behavior": cty.StringVal("allow_if_empty"),
			"enforce_permission_ceiling":     cty.BoolVal(true),
		})

		assert.JSONEq(t, `{
			"name": "renamed",
			"organization_deletion_behavior": "allow_if_empty",
			"enforce_permission_ceiling": true
		}`, body)
	})

	t.Run("it sends the connection deletion behavior", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"connection_deletion_behavior": cty.StringVal("allow_if_empty")})

		assert.JSONEq(t, `{"connection_deletion_behavior": "allow_if_empty"}`, body)
	})

	t.Run("it sends is_default true", func(t *testing.T) {
		assert.JSONEq(t, `{"is_default": true}`, update(t, map[string]cty.Value{"is_default": cty.BoolVal(true)}))
	})

	t.Run("it sends is_default false when the argument is removed from the default template", func(t *testing.T) {
		remote := remoteTemplate()
		isDefault := true
		remote.IsDefault = &isDefault

		values := unchangedConfig()
		delete(values, "is_default")

		data := updateData(t, remote, rawConfig(t, values))

		assert.JSONEq(t, `{"is_default": false}`, requestJSON(t, expandOrganizationTemplateUpdate(data)))
	})

	t.Run("it sends a null when a reference is removed", func(t *testing.T) {
		values := unchangedConfig()
		delete(values, "connection_profile_id")
		delete(values, "user_attribute_profile_id")
		delete(values, "invitation_landing_client_id")

		data := updateData(t, remoteTemplate(), rawConfig(t, values))

		assert.JSONEq(t, `{
			"connection_profile_id": null,
			"user_attribute_profile_id": null,
			"invitation_landing_client_id": null
		}`, requestJSON(t, expandOrganizationTemplateUpdate(data)))
	})

	t.Run("it sends an empty reference as it is", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"connection_profile_id": cty.StringVal("")})

		assert.JSONEq(t, `{"connection_profile_id": ""}`, body)
	})

	t.Run("it sends a changed reference", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"user_attribute_profile_id": cty.StringVal("uap_2")})

		assert.JSONEq(t, `{"user_attribute_profile_id": "uap_2"}`, body)
	})

	t.Run("it sends the full set when allowed_strategies changes", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"allowed_strategies": stringSet("waad")})

		assert.JSONEq(t, `{"allowed_strategies": ["waad"]}`, body)
	})

	t.Run("it sends an empty list when allowed_strategies is removed", func(t *testing.T) {
		values := unchangedConfig()
		delete(values, "allowed_strategies")

		data := updateData(t, remoteTemplate(), rawConfig(t, values))

		assert.JSONEq(t, `{"allowed_strategies": []}`, requestJSON(t, expandOrganizationTemplateUpdate(data)))
	})

	t.Run("it sends an empty list when admin_roles_assignment is removed", func(t *testing.T) {
		values := unchangedConfig()
		delete(values, "admin_roles_assignment")

		data := updateData(t, remoteTemplate(), rawConfig(t, values))

		assert.JSONEq(t, `{"admin_roles_assignment": []}`, requestJSON(t, expandOrganizationTemplateUpdate(data)))
	})

	t.Run("it sends the changed admin roles", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"admin_roles_assignment": stringSet("rol_2")})

		assert.JSONEq(t, `{"admin_roles_assignment": ["rol_2"]}`, body)
	})

	t.Run("it sends the discovery block as a whole", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"use_for_organization_discovery": discoveryBlock(true, true)})

		assert.JSONEq(t, `{"use_for_organization_discovery": {"default_value": true, "allowed_values": [true]}}`, body)
	})

	t.Run("it sends an empty list of discovery values", func(t *testing.T) {
		body := update(t, map[string]cty.Value{"use_for_organization_discovery": discoveryBlock(false)})

		assert.JSONEq(t, `{"use_for_organization_discovery": {"default_value": false, "allowed_values": []}}`, body)
	})

	t.Run("it sends the third party block when it changes", func(t *testing.T) {
		values := unchangedConfig()
		values["third_party_client_access"] = thirdPartyBlock("block", "block", "allow")

		data := updateData(t, remoteTemplate(), rawConfig(t, values))
		request := expandOrganizationTemplateUpdate(data)

		require.NotNil(t, request.ThirdPartyClientAccess)
		assert.Equal(t, management.OrganizationTemplateThirdPartyClientAccessDefaultValueEnumBlock, request.ThirdPartyClientAccess.DefaultValue)
		assert.ElementsMatch(t,
			[]management.OrganizationTemplateThirdPartyClientAccessEnum{"allow", "block"},
			request.ThirdPartyClientAccess.AllowedValues,
		)
	})
}
