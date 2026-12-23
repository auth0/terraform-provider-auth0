package metricstream

import (
	"fmt"
	"maps"
	"time"

	managementv3 "github.com/auth0/go-auth0/v3/management"
)

// metricStream is the view of a metric stream response that does not depend on the destination type.
//
// The go-auth0 v3 union types decode every response as a Datadog stream. The SDK tries the Datadog member first,
// and decodes it with a plain `json.Unmarshal`, which accepts any object and does not check `destination.type`.
// For an OTLP or CloudWatch stream, `destination.type` is still correct,
// but the other configuration fields are only in the extra properties. This view hides that, and it
// also works once the SDK decodes the variants correctly.
type metricStream struct {
	id                string
	name              string
	status            string
	subscriptions     []string
	createdAt         time.Time
	updatedAt         time.Time
	destinationType   string
	destinationConfig map[string]interface{}
}

// normalize converts the members of a response union into one metricStream.
// It prefers a member that is not Datadog, because the SDK only sets that member when it decodes correctly.
func normalize(
	datadog *managementv3.DatadogMetricStream,
	otlp *managementv3.OtlpMetricStream,
	cloudWatch *managementv3.CloudWatchMetricStream,
) (*metricStream, error) {
	var stream *metricStream

	switch {
	case otlp != nil:
		stream = fromOtlp(otlp)
	case cloudWatch != nil:
		stream = fromCloudWatch(cloudWatch)
	case datadog != nil:
		stream = fromDatadog(datadog)
	default:
		return nil, fmt.Errorf("the API returned an empty metric stream")
	}

	// The by-ID routes of the API do not check the stream type, so an ID of another stream type can reach here.
	switch stream.destinationType {
	case destinationDatadog, destinationOtlp, destinationCloudWatch:
		return stream, nil
	default:
		return nil, fmt.Errorf(
			"the stream %q has the destination type %q, which is not a metric stream destination. "+
				"Use the ID of a metric stream",
			stream.id,
			stream.destinationType,
		)
	}
}

func fromDatadog(response *managementv3.DatadogMetricStream) *metricStream {
	destination := response.GetDestination()
	configuration := destination.GetConfiguration()

	config := copyMap(configuration.GetExtraProperties())
	setIfNotEmpty(config, "site", configuration.GetSite())

	return &metricStream{
		id:                response.GetID(),
		name:              response.GetName(),
		status:            string(response.GetStatus()),
		subscriptions:     subscriptionsToStrings(response.GetSubscriptions()),
		createdAt:         response.GetCreatedAt(),
		updatedAt:         response.GetUpdatedAt(),
		destinationType:   string(destination.GetType()),
		destinationConfig: config,
	}
}

func fromOtlp(response *managementv3.OtlpMetricStream) *metricStream {
	destination := response.GetDestination()
	configuration := destination.GetConfiguration()

	config := copyMap(configuration.GetExtraProperties())
	setIfNotEmpty(config, "endpoint", configuration.GetEndpoint())
	setIfNotEmpty(config, "protocol", string(configuration.GetProtocol()))
	setIfNotEmpty(config, "auth_type", string(configuration.GetAuthType()))
	setIfNotEmpty(config, "auth_header_name", configuration.GetAuthHeaderName())
	setIfNotEmpty(config, "provider", string(configuration.GetProvider()))

	return &metricStream{
		id:                response.GetID(),
		name:              response.GetName(),
		status:            string(response.GetStatus()),
		subscriptions:     subscriptionsToStrings(response.GetSubscriptions()),
		createdAt:         response.GetCreatedAt(),
		updatedAt:         response.GetUpdatedAt(),
		destinationType:   string(destination.GetType()),
		destinationConfig: config,
	}
}

func fromCloudWatch(response *managementv3.CloudWatchMetricStream) *metricStream {
	destination := response.GetDestination()
	configuration := destination.GetConfiguration()

	config := copyMap(configuration.GetExtraProperties())
	setIfNotEmpty(config, "region", configuration.GetRegion())

	return &metricStream{
		id:                response.GetID(),
		name:              response.GetName(),
		status:            string(response.GetStatus()),
		subscriptions:     subscriptionsToStrings(response.GetSubscriptions()),
		createdAt:         response.GetCreatedAt(),
		updatedAt:         response.GetUpdatedAt(),
		destinationType:   string(destination.GetType()),
		destinationConfig: config,
	}
}

func subscriptionsToStrings(subscriptions []*managementv3.MetricTypes) []string {
	result := make([]string, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		if subscription == nil {
			continue
		}
		result = append(result, string(subscription.MetricType))
	}

	return result
}

func copyMap(source map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{}, len(source))
	maps.Copy(result, source)

	return result
}

func setIfNotEmpty(target map[string]interface{}, key, value string) {
	if value != "" {
		target[key] = value
	}
}

func stringFromMap(source map[string]interface{}, key string) string {
	value, ok := source[key].(string)
	if !ok {
		return ""
	}

	return value
}
