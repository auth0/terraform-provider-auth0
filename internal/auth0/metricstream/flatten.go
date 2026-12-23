package metricstream

import (
	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/value"
)

func flattenMetricStream(data *schema.ResourceData, stream *metricStream) error {
	result := multierror.Append(
		data.Set("name", stream.name),
		data.Set("status", stream.status),
		data.Set("subscriptions", flattenSubscriptions(stream.subscriptions)),
		data.Set("created_at", value.FormatTime(stream.createdAt)),
		data.Set("updated_at", value.FormatTime(stream.updatedAt)),
		data.Set("destination", flattenDestination(data, stream)),
	)

	return result.ErrorOrNil()
}

func flattenSubscriptions(metricTypes []string) []interface{} {
	subscriptions := make([]interface{}, 0, len(metricTypes))
	for _, metricType := range metricTypes {
		subscriptions = append(subscriptions, map[string]interface{}{"metric_type": metricType})
	}

	return subscriptions
}

func flattenDestination(data *schema.ResourceData, stream *metricStream) []interface{} {
	config := stream.destinationConfig
	destination := map[string]interface{}{"type": stream.destinationType}

	switch stream.destinationType {
	case destinationDatadog:
		destination[blockDatadog] = []interface{}{
			withSecrets(data, blockDatadog, map[string]interface{}{
				"site": stringFromMap(config, "site"),
			}),
		}

	case destinationOtlp:
		destination[blockOtlp] = []interface{}{
			withSecrets(data, blockOtlp, map[string]interface{}{
				"endpoint":         stringFromMap(config, "endpoint"),
				"protocol":         stringFromMap(config, "protocol"),
				"auth_type":        stringFromMap(config, "auth_type"),
				"auth_header_name": stringFromMap(config, "auth_header_name"),
				"provider":         stringFromMap(config, "provider"),
			}),
		}

	case destinationCloudWatch:
		destination[blockCloudWatch] = []interface{}{
			withSecrets(data, blockCloudWatch, map[string]interface{}{
				"region": stringFromMap(config, "region"),
			}),
		}
	}

	return []interface{}{destination}
}

// withSecrets keeps the secret fields from the prior state or the configuration, because the API never returns them.
func withSecrets(data *schema.ResourceData, block string, flattened map[string]interface{}) map[string]interface{} {
	if apiKey, ok := data.GetOk(destinationFieldPath(block, "api_key")); ok {
		flattened["api_key"] = apiKey
	}

	if version, ok := data.GetOk(destinationFieldPath(block, "api_key_wo_version")); ok {
		flattened["api_key_wo_version"] = version
	}

	return flattened
}
