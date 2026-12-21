package metricstream

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	managementv3 "github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const metricStreamBody = `{
	"id": "est_aaaaaaaaaaaaaaaaaaaaaa",
	"name": "my-stream",
	"status": "enabled",
	"subscriptions": [{"metric_type": "auth0.api_request.count"}],
	"destination": %s,
	"created_at": "2026-12-15T10:00:00.000Z",
	"updated_at": "2026-12-15T11:00:00.000Z"
}`

func decodeGetResponse(t *testing.T, destination string) *managementv3.GetMetricStreamResponseContent {
	t.Helper()

	body := []byte(fmt.Sprintf(metricStreamBody, destination))

	var response managementv3.GetMetricStreamResponseContent
	require.NoError(t, json.Unmarshal(body, &response))

	return &response
}

func normalizeGet(t *testing.T, destination string) (*metricStream, error) {
	t.Helper()

	response := decodeGetResponse(t, destination)

	return normalize(
		response.GetDatadogMetricStream(),
		response.GetOtlpMetricStream(),
		response.GetCloudWatchMetricStream(),
	)
}

func TestSchemaIsValid(t *testing.T) {
	require.NoError(t, NewResource().InternalValidate(nil, true))
	require.NoError(t, NewDataSource().InternalValidate(nil, false))
}

func TestDataSourceHasNoSecrets(t *testing.T) {
	destination, ok := dataSourceSchema()["destination"].Elem.(*schema.Resource)
	require.True(t, ok)

	for _, block := range destinationBlocks {
		blockResource, ok := destination.Schema[block].Elem.(*schema.Resource)
		require.True(t, ok)
		assert.NotContains(t, blockResource.Schema, "api_key")
		assert.NotContains(t, blockResource.Schema, "api_key_wo")
		assert.NotContains(t, blockResource.Schema, "api_key_wo_version")
	}
}

func TestNormalize(t *testing.T) {
	t.Run("datadog", func(t *testing.T) {
		stream, err := normalizeGet(t, `{"type":"datadog","configuration":{"site":"datadoghq.com"}}`)
		require.NoError(t, err)

		assert.Equal(t, "est_aaaaaaaaaaaaaaaaaaaaaa", stream.id)
		assert.Equal(t, "my-stream", stream.name)
		assert.Equal(t, "enabled", stream.status)
		assert.Equal(t, []string{"auth0.api_request.count"}, stream.subscriptions)
		assert.Equal(t, destinationDatadog, stream.destinationType)
		assert.Equal(t, "datadoghq.com", stream.destinationConfig["site"])
	})

	// The SDK decodes every body as a Datadog stream, so the configuration is only in the extra properties.
	t.Run("otlp", func(t *testing.T) {
		stream, err := normalizeGet(t, `{"type":"otlp","configuration":{
			"endpoint":"https://otlp.example.com","protocol":"http","auth_type":"api_key",
			"auth_header_name":"api-key","provider":"new_relic"}}`)
		require.NoError(t, err)

		assert.Equal(t, destinationOtlp, stream.destinationType)
		assert.Equal(t, "https://otlp.example.com", stream.destinationConfig["endpoint"])
		assert.Equal(t, "http", stream.destinationConfig["protocol"])
		assert.Equal(t, "api_key", stream.destinationConfig["auth_type"])
		assert.Equal(t, "api-key", stream.destinationConfig["auth_header_name"])
		assert.Equal(t, "new_relic", stream.destinationConfig["provider"])
	})

	t.Run("cloudwatch", func(t *testing.T) {
		stream, err := normalizeGet(t, `{"type":"cloudwatch","configuration":{"region":"us-east-1"}}`)
		require.NoError(t, err)

		assert.Equal(t, destinationCloudWatch, stream.destinationType)
		assert.Equal(t, "us-east-1", stream.destinationConfig["region"])
	})

	t.Run("typed members are preferred when the SDK decodes them", func(t *testing.T) {
		otlp := &managementv3.OtlpMetricStream{}
		require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(metricStreamBody,
			`{"type":"otlp","configuration":{"endpoint":"https://otlp.example.com","protocol":"grpc"}}`)), otlp))

		stream, err := normalize(&managementv3.DatadogMetricStream{}, otlp, nil)
		require.NoError(t, err)

		assert.Equal(t, destinationOtlp, stream.destinationType)
		assert.Equal(t, "https://otlp.example.com", stream.destinationConfig["endpoint"])
		assert.Equal(t, "grpc", stream.destinationConfig["protocol"])
	})

	t.Run("a stream of another type is rejected", func(t *testing.T) {
		_, err := normalizeGet(t, `{"type":"webhook","configuration":{"webhook_endpoint":"https://example.com"}}`)
		assert.ErrorContains(t, err, `destination type "webhook"`)
	})

	t.Run("an empty response is rejected", func(t *testing.T) {
		_, err := normalize(nil, nil, nil)
		assert.Error(t, err)
	})
}

func newResourceData(t *testing.T, raw map[string]interface{}) *schema.ResourceData {
	t.Helper()

	return schema.TestResourceDataRaw(t, NewResource().Schema, raw)
}

func marshal(t *testing.T, value interface{}) string {
	t.Helper()

	body, err := json.Marshal(value)
	require.NoError(t, err)

	return string(body)
}

func subscriptionsInput() []interface{} {
	return []interface{}{map[string]interface{}{"metric_type": metricTypeValues[0]}}
}

func destinationInput(destinationType, block string, configuration map[string]interface{}) []interface{} {
	destination := map[string]interface{}{"type": destinationType}
	if block != "" {
		destination[block] = []interface{}{configuration}
	}

	return []interface{}{destination}
}

func TestExpandMetricStreamCreate(t *testing.T) {
	subscriptions := subscriptionsInput()

	t.Run("datadog", func(t *testing.T) {
		data := newResourceData(t, map[string]interface{}{
			"name":          "my-stream",
			"subscriptions": subscriptions,
			"destination": destinationInput(destinationDatadog, blockDatadog, map[string]interface{}{
				"site":    "datadoghq.com",
				"api_key": "dd-key",
			}),
		})

		request, err := expandMetricStreamCreate(data)
		require.NoError(t, err)

		assert.JSONEq(t, `{
			"name":"my-stream",
			"subscriptions":[{"metric_type":"auth0.api_request.count"}],
			"destination":{"type":"datadog","configuration":{"site":"datadoghq.com","api_key":"dd-key"}}
		}`, marshal(t, request))
	})

	t.Run("otlp with every field", func(t *testing.T) {
		data := newResourceData(t, map[string]interface{}{
			"name":          "my-stream",
			"status":        "disabled",
			"subscriptions": subscriptions,
			"destination": destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{
				"endpoint":         "https://otlp.example.com",
				"protocol":         "grpc",
				"auth_type":        "api_key",
				"auth_header_name": "api-key",
				"provider":         "new_relic",
				"api_key":          "otlp-key",
			}),
		})

		request, err := expandMetricStreamCreate(data)
		require.NoError(t, err)

		assert.JSONEq(t, `{
			"name":"my-stream",
			"status":"disabled",
			"subscriptions":[{"metric_type":"auth0.api_request.count"}],
			"destination":{"type":"otlp","configuration":{
				"endpoint":"https://otlp.example.com","protocol":"grpc","auth_type":"api_key",
				"auth_header_name":"api-key","provider":"new_relic","api_key":"otlp-key"}}
		}`, marshal(t, request))
	})

	t.Run("otlp sends only the fields that are set", func(t *testing.T) {
		data := newResourceData(t, map[string]interface{}{
			"name":          "my-stream",
			"subscriptions": subscriptions,
			"destination": destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{
				"endpoint": "https://otlp.example.com",
				"api_key":  "otlp-key",
			}),
		})

		request, err := expandMetricStreamCreate(data)
		require.NoError(t, err)

		assert.JSONEq(t, `{
			"name":"my-stream",
			"subscriptions":[{"metric_type":"auth0.api_request.count"}],
			"destination":{"type":"otlp","configuration":{"endpoint":"https://otlp.example.com","api_key":"otlp-key"}}
		}`, marshal(t, request))
	})

	t.Run("cloudwatch", func(t *testing.T) {
		data := newResourceData(t, map[string]interface{}{
			"name":          "my-stream",
			"subscriptions": subscriptions,
			"destination": destinationInput(destinationCloudWatch, blockCloudWatch, map[string]interface{}{
				"region":  "us-east-1",
				"api_key": "cw-key",
			}),
		})

		request, err := expandMetricStreamCreate(data)
		require.NoError(t, err)

		assert.JSONEq(t, `{
			"name":"my-stream",
			"subscriptions":[{"metric_type":"auth0.api_request.count"}],
			"destination":{"type":"cloudwatch","configuration":{"region":"us-east-1","api_key":"cw-key"}}
		}`, marshal(t, request))
	})

	t.Run("the block of the destination type is required", func(t *testing.T) {
		data := newResourceData(t, map[string]interface{}{
			"name":          "my-stream",
			"subscriptions": subscriptions,
			"destination": destinationInput(destinationOtlp, blockDatadog, map[string]interface{}{
				"site":    "datadoghq.com",
				"api_key": "dd-key",
			}),
		})

		_, err := expandMetricStreamCreate(data)
		assert.ErrorContains(t, err, "destination.otlp_configuration is required")
	})
}

func TestExpandMetricStreamUpdateSendsNoDestination(t *testing.T) {
	data := newResourceData(t, map[string]interface{}{
		"name":          "renamed",
		"status":        "disabled",
		"subscriptions": subscriptionsInput(),
		"destination": destinationInput(destinationOtlp, blockDatadog, map[string]interface{}{
			"site":    "datadoghq.com",
			"api_key": "dd-key",
		}),
	})

	request := expandMetricStreamUpdate(data)

	assert.JSONEq(t, `{
		"name":"renamed",
		"status":"disabled",
		"subscriptions":[{"metric_type":"auth0.api_request.count"}]
	}`, marshal(t, request))
}

func TestFlattenMetricStream(t *testing.T) {
	flatten := func(t *testing.T, destination string, prior map[string]interface{}) *schema.ResourceData {
		t.Helper()

		stream, err := normalizeGet(t, destination)
		require.NoError(t, err)

		data := newResourceData(t, prior)
		require.NoError(t, flattenMetricStream(data, stream))

		return data
	}

	t.Run("otlp keeps the secret from the configuration", func(t *testing.T) {
		data := flatten(t, `{"type":"otlp","configuration":{
			"endpoint":"https://otlp.example.com","protocol":"http","auth_type":"api_key","auth_header_name":"api-key"}}`,
			map[string]interface{}{
				"destination": destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{
					"endpoint":           "https://otlp.example.com",
					"api_key":            "otlp-key",
					"api_key_wo_version": 2,
				}),
			})

		assert.Equal(t, "my-stream", data.Get("name"))
		assert.Equal(t, "enabled", data.Get("status"))
		assert.Equal(t, "otlp", data.Get("destination.0.type"))
		assert.Equal(t, 1, data.Get("subscriptions").(*schema.Set).Len())
		assert.Equal(t, "2026-12-15T10:00:00Z", data.Get("created_at"))
		assert.Equal(t, "2026-12-15T11:00:00Z", data.Get("updated_at"))
		assert.Equal(t, "https://otlp.example.com", data.Get("destination.0.otlp_configuration.0.endpoint"))
		assert.Equal(t, "http", data.Get("destination.0.otlp_configuration.0.protocol"))
		assert.Equal(t, "api_key", data.Get("destination.0.otlp_configuration.0.auth_type"))
		assert.Equal(t, "api-key", data.Get("destination.0.otlp_configuration.0.auth_header_name"))
		assert.Equal(t, "", data.Get("destination.0.otlp_configuration.0.provider"))
		assert.Equal(t, "otlp-key", data.Get("destination.0.otlp_configuration.0.api_key"))
		assert.Equal(t, 2, data.Get("destination.0.otlp_configuration.0.api_key_wo_version"))
		assert.Empty(t, data.Get("destination.0.datadog_configuration"))
	})

	t.Run("datadog without a prior secret, as after an import", func(t *testing.T) {
		data := flatten(t, `{"type":"datadog","configuration":{"site":"datadoghq.com"}}`, map[string]interface{}{})

		assert.Equal(t, "datadoghq.com", data.Get("destination.0.datadog_configuration.0.site"))
		assert.Equal(t, "", data.Get("destination.0.datadog_configuration.0.api_key"))
	})

	t.Run("cloudwatch", func(t *testing.T) {
		data := flatten(t, `{"type":"cloudwatch","configuration":{"region":"us-east-1"}}`, map[string]interface{}{})

		assert.Equal(t, "cloudwatch", data.Get("destination.0.type"))
		assert.Equal(t, "us-east-1", data.Get("destination.0.cloudwatch_configuration.0.region"))
	})
}

func TestDestinationValidation(t *testing.T) {
	otlpBlock := map[string]interface{}{"endpoint": "https://otlp.example.com", "api_key": "key"}
	datadogBlock := map[string]interface{}{"site": "datadoghq.com", "api_key": "key"}

	config := func(destination []interface{}) *terraform.ResourceConfig {
		return terraform.NewResourceConfigRaw(map[string]interface{}{
			"name":          "my-stream",
			"subscriptions": subscriptionsInput(),
			"destination":   destination,
		})
	}

	// The diff reads the raw configuration from the state, because it is not part of the plan.
	withRawConfig := func(t *testing.T, state *terraform.InstanceState, destination []interface{}) *terraform.InstanceState {
		t.Helper()

		encoded, err := json.Marshal(map[string]interface{}{
			"name":          "my-stream",
			"subscriptions": subscriptionsInput(),
			"destination":   destination,
		})
		require.NoError(t, err)

		raw, err := ctyjson.Unmarshal(encoded, NewResource().CoreConfigSchema().ImpliedType())
		require.NoError(t, err)

		state.RawConfig = raw

		return state
	}

	t.Run("one block that matches the type is valid", func(t *testing.T) {
		resource := NewResource()
		destination := destinationInput(destinationOtlp, blockOtlp, otlpBlock)

		assert.False(t, resource.Validate(config(destination)).HasError())

		_, err := resource.Diff(context.Background(), nil, config(destination), nil)
		assert.NoError(t, err)
	})

	t.Run("no block is rejected", func(t *testing.T) {
		destination := destinationInput(destinationOtlp, "", nil)

		_, err := NewResource().Diff(context.Background(), nil, config(destination), nil)
		assert.ErrorContains(t, err, "destination.otlp_configuration is required")
	})

	t.Run("two blocks are rejected", func(t *testing.T) {
		destination := destinationInput(destinationOtlp, blockOtlp, otlpBlock)
		destination[0].(map[string]interface{})[blockDatadog] = []interface{}{datadogBlock}

		_, err := NewResource().Diff(context.Background(), nil, config(destination), nil)
		assert.ErrorContains(t, err, "destination.datadog_configuration must not be set")
	})

	t.Run("a block that does not match the type is rejected", func(t *testing.T) {
		destination := destinationInput(destinationOtlp, blockDatadog, datadogBlock)

		_, err := NewResource().Diff(context.Background(), nil, config(destination), nil)
		assert.ErrorContains(t, err, "destination.otlp_configuration is required")
	})

	t.Run("an unsupported type is rejected", func(t *testing.T) {
		destination := destinationInput("webhook", blockOtlp, otlpBlock)

		assert.True(t, NewResource().Validate(config(destination)).HasError())
	})

	// The schema does not require a key, so that the configuration of an imported stream is valid.
	t.Run("a missing key passes the schema validation", func(t *testing.T) {
		destination := destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{"endpoint": "https://otlp.example.com"})

		assert.False(t, NewResource().Validate(config(destination)).HasError())
	})

	t.Run("both keys are rejected", func(t *testing.T) {
		destination := destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{
			"endpoint":           "https://otlp.example.com",
			"api_key":            "key",
			"api_key_wo":         "key",
			"api_key_wo_version": 1,
		})

		assert.True(t, NewResource().Validate(config(destination)).HasError())
	})

	t.Run("a new stream without a key is rejected", func(t *testing.T) {
		destination := destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{"endpoint": "https://otlp.example.com"})

		state := withRawConfig(t, &terraform.InstanceState{}, destination)

		_, err := NewResource().Diff(context.Background(), state, config(destination), nil)
		assert.ErrorContains(t, err, "destination.otlp_configuration must set one of")
	})

	t.Run("an imported stream without a key is valid until the destination changes", func(t *testing.T) {
		state := &terraform.InstanceState{
			ID: "est_aaaaaaaaaaaaaaaaaaaaaa",
			Attributes: map[string]string{
				"id":                                 "est_aaaaaaaaaaaaaaaaaaaaaa",
				"name":                               "my-stream",
				"status":                             "enabled",
				"subscriptions.#":                    "1",
				"destination.#":                      "1",
				"destination.0.type":                 destinationOtlp,
				"destination.0.otlp_configuration.#": "1",
				"destination.0.otlp_configuration.0.endpoint":  "https://otlp.example.com",
				"destination.0.otlp_configuration.0.protocol":  "http",
				"destination.0.datadog_configuration.#":        "0",
				"destination.0.cloudwatch_configuration.#":     "0",
				"destination.0.otlp_configuration.0.auth_type": "",
			},
		}

		unchanged := destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{"endpoint": "https://otlp.example.com"})
		state.RawConfig = withRawConfig(t, &terraform.InstanceState{}, unchanged).RawConfig
		_, err := NewResource().Diff(context.Background(), state, config(unchanged), nil)
		assert.NoError(t, err)

		changed := destinationInput(destinationOtlp, blockOtlp, map[string]interface{}{"endpoint": "https://other.example.com"})
		state.RawConfig = withRawConfig(t, &terraform.InstanceState{}, changed).RawConfig
		_, err = NewResource().Diff(context.Background(), state, config(changed), nil)
		assert.ErrorContains(t, err, "destination.otlp_configuration must set one of")
	})
}

// The API never returns the key, so an imported stream has none in the state.
// A key set in the configuration after the import replaces the stream, like any other key change.
func TestImportedStreamKeyChange(t *testing.T) {
	replaces := func(t *testing.T, block map[string]interface{}) bool {
		t.Helper()

		state := &terraform.InstanceState{
			ID: "est_aaaaaaaaaaaaaaaaaaaaaa",
			Attributes: map[string]string{
				"id":                                 "est_aaaaaaaaaaaaaaaaaaaaaa",
				"name":                               "my-stream",
				"status":                             "enabled",
				"subscriptions.#":                    "1",
				"destination.#":                      "1",
				"destination.0.type":                 destinationOtlp,
				"destination.0.otlp_configuration.#": "1",
				"destination.0.otlp_configuration.0.endpoint": "https://otlp.example.com",
				"destination.0.otlp_configuration.0.protocol": "http",
				"destination.0.datadog_configuration.#":       "0",
				"destination.0.cloudwatch_configuration.#":    "0",
			},
		}

		block["endpoint"] = "https://otlp.example.com"
		destination := destinationInput(destinationOtlp, blockOtlp, block)
		input := map[string]interface{}{"name": "my-stream", "subscriptions": subscriptionsInput(), "destination": destination}

		encoded, err := json.Marshal(input)
		require.NoError(t, err)

		state.RawConfig, err = ctyjson.Unmarshal(encoded, NewResource().CoreConfigSchema().ImpliedType())
		require.NoError(t, err)

		diff, err := NewResource().Diff(context.Background(), state, terraform.NewResourceConfigRaw(input), nil)
		require.NoError(t, err)

		return diff != nil && diff.RequiresNew()
	}

	assert.False(t, replaces(t, map[string]interface{}{}))
	assert.True(t, replaces(t, map[string]interface{}{"api_key": "key"}))
	assert.True(t, replaces(t, map[string]interface{}{"api_key_wo": "key", "api_key_wo_version": 2}))
}

func TestValidateAPIKey(t *testing.T) {
	rawConfig := func(configuration map[string]cty.Value) cty.Value {
		destination := cty.ObjectVal(map[string]cty.Value{
			blockOtlp: cty.ListVal([]cty.Value{cty.ObjectVal(configuration)}),
		})

		return cty.ObjectVal(map[string]cty.Value{"destination": cty.ListVal([]cty.Value{destination})})
	}

	unset := cty.NullVal(cty.String)

	t.Run("a key is set", func(t *testing.T) {
		raw := rawConfig(map[string]cty.Value{"api_key": cty.StringVal("key"), "api_key_wo": unset})
		assert.NoError(t, validateAPIKey(raw, blockOtlp))
	})

	t.Run("a write-only key is set", func(t *testing.T) {
		raw := rawConfig(map[string]cty.Value{"api_key": unset, "api_key_wo": cty.StringVal("key")})
		assert.NoError(t, validateAPIKey(raw, blockOtlp))
	})

	t.Run("an unknown key counts as set", func(t *testing.T) {
		raw := rawConfig(map[string]cty.Value{"api_key": cty.UnknownVal(cty.String), "api_key_wo": unset})
		assert.NoError(t, validateAPIKey(raw, blockOtlp))
	})

	t.Run("no key is rejected", func(t *testing.T) {
		raw := rawConfig(map[string]cty.Value{"api_key": unset, "api_key_wo": unset})
		assert.EqualError(t, validateAPIKey(raw, blockOtlp),
			"destination.otlp_configuration must set one of `api_key`, `api_key_wo`, but sets none")
	})

	t.Run("a missing block or configuration is left to the block check", func(t *testing.T) {
		raw := rawConfig(map[string]cty.Value{"api_key": unset, "api_key_wo": unset})
		assert.NoError(t, validateAPIKey(raw, blockDatadog))
		assert.NoError(t, validateAPIKey(cty.NullVal(cty.EmptyObject), blockOtlp))
	})
}

func TestWriteOnlyAPIKey(t *testing.T) {
	configuration := cty.ObjectVal(map[string]cty.Value{"api_key_wo": cty.StringVal("key")})
	configurationType := configuration.Type()

	rawConfig := func(blocks cty.Value) cty.Value {
		destination := cty.ObjectVal(map[string]cty.Value{blockOtlp: blocks})

		return cty.ObjectVal(map[string]cty.Value{"destination": cty.ListVal([]cty.Value{destination})})
	}

	assert.Equal(t, "key", writeOnlyAPIKey(rawConfig(cty.ListVal([]cty.Value{configuration})), blockOtlp))

	for name, blocks := range map[string]cty.Value{
		"empty":   cty.ListValEmpty(configurationType),
		"null":    cty.NullVal(cty.List(configurationType)),
		"unknown": cty.UnknownVal(cty.List(configurationType)),
		"unset key": cty.ListVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{"api_key_wo": cty.NullVal(cty.String)}),
		}),
		"unknown key": cty.ListVal([]cty.Value{
			cty.ObjectVal(map[string]cty.Value{"api_key_wo": cty.UnknownVal(cty.String)}),
		}),
	} {
		assert.Empty(t, writeOnlyAPIKey(rawConfig(blocks), blockOtlp), name)
	}

	assert.Empty(t, writeOnlyAPIKey(cty.NullVal(cty.EmptyObject), blockOtlp), "null configuration")
}
