package metricstream

import (
	"fmt"
	"sort"

	managementv3 "github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func expandMetricStreamCreate(data *schema.ResourceData) (*managementv3.CreateMetricStreamRequestContent, error) {
	name := data.Get("name").(string)
	subscriptions := expandSubscriptions(data)
	status := expandStatus(data)

	destinationType := data.Get("destination.0.type").(string)

	switch destinationType {
	case destinationDatadog:
		if !hasBlock(data, blockDatadog) {
			return nil, missingBlockError(destinationType, blockDatadog)
		}

		return &managementv3.CreateMetricStreamRequestContent{
			CreateMetricStreamDatadogRequestContent: &managementv3.CreateMetricStreamDatadogRequestContent{
				Name:          name,
				Subscriptions: subscriptions,
				Status:        status,
				Destination: &managementv3.DatadogMetricStreamDestination{
					Type: managementv3.DatadogDestinationTypeEnumDatadog,
					Configuration: &managementv3.DatadogMetricStreamConfiguration{
						Site:   data.Get(destinationFieldPath(blockDatadog, "site")).(string),
						APIKey: expandAPIKey(data, blockDatadog),
					},
				},
			},
		}, nil

	case destinationOtlp:
		if !hasBlock(data, blockOtlp) {
			return nil, missingBlockError(destinationType, blockOtlp)
		}

		return &managementv3.CreateMetricStreamRequestContent{
			CreateMetricStreamOtlpRequestContent: &managementv3.CreateMetricStreamOtlpRequestContent{
				Name:          name,
				Subscriptions: subscriptions,
				Status:        status,
				Destination: &managementv3.OtlpMetricStreamDestination{
					Type:          managementv3.OtlpDestinationTypeEnumOtlp,
					Configuration: expandOtlpConfiguration(data),
				},
			},
		}, nil

	case destinationCloudWatch:
		if !hasBlock(data, blockCloudWatch) {
			return nil, missingBlockError(destinationType, blockCloudWatch)
		}

		return &managementv3.CreateMetricStreamRequestContent{
			CreateMetricStreamCloudWatchRequestContent: &managementv3.CreateMetricStreamCloudWatchRequestContent{
				Name:          name,
				Subscriptions: subscriptions,
				Status:        status,
				Destination: &managementv3.CloudWatchMetricStreamDestination{
					Type: managementv3.CloudWatchDestinationTypeEnumCloudwatch,
					Configuration: &managementv3.CloudWatchMetricStreamConfiguration{
						Region: data.Get(destinationFieldPath(blockCloudWatch, "region")).(string),
						APIKey: expandAPIKey(data, blockCloudWatch),
					},
				},
			},
		}, nil

	default:
		return nil, fmt.Errorf("unsupported destination type %q", destinationType)
	}
}

// expandMetricStreamUpdate only sends the top-level fields that changed.
// A change to the destination replaces the stream, because the API rejects a PATCH with a destination.
func expandMetricStreamUpdate(data *schema.ResourceData) *managementv3.UpdateMetricStreamRequestContent {
	request := &managementv3.UpdateMetricStreamRequestContent{}

	if data.HasChange("name") {
		name := data.Get("name").(string)
		request.Name = &name
	}

	if data.HasChange("status") {
		request.Status = expandStatus(data)
	}

	if data.HasChange("subscriptions") {
		request.Subscriptions = expandSubscriptions(data)
	}

	return request
}

func expandOtlpConfiguration(data *schema.ResourceData) *managementv3.OtlpMetricStreamConfiguration {
	configuration := &managementv3.OtlpMetricStreamConfiguration{
		Endpoint: data.Get(destinationFieldPath(blockOtlp, "endpoint")).(string),
		APIKey:   expandAPIKey(data, blockOtlp),
	}

	if protocol := data.Get(destinationFieldPath(blockOtlp, "protocol")).(string); protocol != "" {
		value := managementv3.OtlpProtocolEnum(protocol)
		configuration.Protocol = &value
	}

	if authType := data.Get(destinationFieldPath(blockOtlp, "auth_type")).(string); authType != "" {
		value := managementv3.OtlpAuthTypeEnum(authType)
		configuration.AuthType = &value
	}

	if headerName := data.Get(destinationFieldPath(blockOtlp, "auth_header_name")).(string); headerName != "" {
		configuration.AuthHeaderName = &headerName
	}

	if provider := data.Get(destinationFieldPath(blockOtlp, "provider")).(string); provider != "" {
		value := managementv3.OtlpMetricStreamProviderEnum(provider)
		configuration.Provider = &value
	}

	return configuration
}

// expandSubscriptions sorts the metric types, because a set has no order.
func expandSubscriptions(data *schema.ResourceData) []*managementv3.MetricTypes {
	values := data.Get("subscriptions").(*schema.Set).List()

	subscriptions := make([]*managementv3.MetricTypes, 0, len(values))
	for _, value := range values {
		subscription, ok := value.(map[string]interface{})
		if !ok {
			continue
		}

		subscriptions = append(subscriptions, &managementv3.MetricTypes{
			MetricType: managementv3.MetricStreamMetricTypeEnum(subscription["metric_type"].(string)),
		})
	}

	sort.Slice(subscriptions, func(i, j int) bool {
		return subscriptions[i].MetricType < subscriptions[j].MetricType
	})

	return subscriptions
}

func expandStatus(data *schema.ResourceData) *managementv3.MetricStreamStatusEnum {
	status, ok := data.GetOk("status")
	if !ok {
		return nil
	}

	value := managementv3.MetricStreamStatusEnum(status.(string))

	return &value
}

// expandAPIKey prefers the write-only key. The write-only value is not in the plan or the state,
// so it is read from the raw configuration.
func expandAPIKey(data *schema.ResourceData, block string) string {
	if key := writeOnlyAPIKey(data, block); key != "" {
		return key
	}

	return data.Get(destinationFieldPath(block, "api_key")).(string)
}

func writeOnlyAPIKey(data *schema.ResourceData, block string) string {
	rawConfig := data.GetRawConfig()
	if rawConfig.IsNull() {
		return ""
	}

	destination, ok := firstElement(rawConfig.GetAttr("destination"))
	if !ok {
		return ""
	}

	configuration, ok := firstElement(destination.GetAttr(block))
	if !ok {
		return ""
	}

	key := configuration.GetAttr("api_key_wo")
	if key.IsNull() || !key.IsKnown() {
		return ""
	}

	return key.AsString()
}

// firstElement returns the first element of a block list, if the list is known and not empty.
func firstElement(blocks cty.Value) (cty.Value, bool) {
	if blocks.IsNull() || !blocks.IsKnown() || blocks.LengthInt() == 0 {
		return cty.NilVal, false
	}

	iterator := blocks.ElementIterator()
	iterator.Next()
	_, element := iterator.Element()

	return element, element.IsKnown() && !element.IsNull()
}

func hasBlock(data *schema.ResourceData, block string) bool {
	blocks, ok := data.Get(destinationBlockPath(block)).([]interface{})

	return ok && len(blocks) > 0
}

func missingBlockError(destinationType, block string) error {
	return fmt.Errorf("destination.%s is required when destination.type is %q", block, destinationType)
}
