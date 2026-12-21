package metricstream

import (
	"context"
	"fmt"
	"maps"
	"strings"

	managementv3 "github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
	"github.com/auth0/terraform-provider-auth0/internal/value"
)

const (
	destinationDatadog    = string(managementv3.DatadogDestinationTypeEnumDatadog)
	destinationOtlp       = string(managementv3.OtlpDestinationTypeEnumOtlp)
	destinationCloudWatch = string(managementv3.CloudWatchDestinationTypeEnumCloudwatch)

	blockDatadog    = "datadog_configuration"
	blockOtlp       = "otlp_configuration"
	blockCloudWatch = "cloudwatch_configuration"
)

var (
	// The API also accepts "metrics_bridge.api_request" (MetricStreamMetricTypeEnumMetricsBridgeAPIRequest)
	// and stores it as "auth0.api_request.count". Both values together are rejected with a 400
	// (duplicate metric type), and the alias alone causes a diff on every plan.
	// So only "auth0.api_request.count" is accepted.
	metricTypeValues = []string{string(managementv3.MetricStreamMetricTypeEnumAuth0APIRequestCount)}

	destinationBlocks     = []string{blockDatadog, blockOtlp, blockCloudWatch}
	destinationTypeValues = []string{destinationDatadog, destinationOtlp, destinationCloudWatch}

	// Maps each destination type to the block that configures it.
	destinationTypeBlocks = map[string]string{
		destinationDatadog:    blockDatadog,
		destinationOtlp:       blockOtlp,
		destinationCloudWatch: blockCloudWatch,
	}

	statusValues = []string{
		string(managementv3.MetricStreamStatusEnumEnabled),
		string(managementv3.MetricStreamStatusEnumDisabled),
	}
	otlpProtocolValues = []string{
		string(managementv3.OtlpProtocolEnumHTTP),
		string(managementv3.OtlpProtocolEnumGrpc),
	}
	otlpAuthTypeValues = []string{
		string(managementv3.OtlpAuthTypeEnumBearer),
		string(managementv3.OtlpAuthTypeEnumAPIKey),
		string(managementv3.OtlpAuthTypeEnumBasic),
	}
	otlpProviderValues = []string{
		string(managementv3.OtlpMetricStreamProviderEnumGrafanaCloud),
		string(managementv3.OtlpMetricStreamProviderEnumNewRelic),
		string(managementv3.OtlpMetricStreamProviderEnumSplunk),
		string(managementv3.OtlpMetricStreamProviderEnumPrometheusOtlp),
		string(managementv3.OtlpMetricStreamProviderEnumCustom),
	}
)

// NewResource returns the auth0_metric_stream resource.
func NewResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: createMetricStream,
		ReadContext:   readMetricStream,
		UpdateContext: updateMetricStream,
		DeleteContext: deleteMetricStream,
		CustomizeDiff: validateDestination,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "Allows you to manage Auth0 Metric Streams. (EA only)",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The name of the metric stream.",
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice(statusValues, false),
				Description:  "The status of the metric stream. One of " + strings.Join(statusValues, ", ") + ".",
			},
			"subscriptions": {
				Type:        schema.TypeSet,
				Required:    true,
				MinItems:    1,
				MaxItems:    100,
				Description: "The metric types this stream is subscribed to.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"metric_type": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice(metricTypeValues, false),
							Description:  "The metric type. One of " + strings.Join(metricTypeValues, ", ") + ".",
						},
					},
				},
			},
			"destination": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Description: "The destination that receives the metrics. " +
					"Set `type` and exactly one `<type>_configuration` block, the one that matches `type`. " +
					"Changing it replaces the metric stream.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:         schema.TypeString,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice(destinationTypeValues, false),
							Description: "The type of the destination. One of " + strings.Join(destinationTypeValues, ", ") +
								". Changing it replaces the metric stream.",
						},
						blockDatadog: destinationBlock(
							blockDatadog,
							"Configuration for the Datadog destination. Required when `type` is `"+destinationDatadog+"`, and must not be set otherwise. "+
								"Any change to this block replaces the metric stream.",
							map[string]*schema.Schema{
								"site": {
									Type:        schema.TypeString,
									Required:    true,
									ForceNew:    true,
									Description: "The Datadog site, for example `datadoghq.com`.",
								},
							},
						),
						blockOtlp: destinationBlock(
							blockOtlp,
							"Configuration for the OTLP destination. Required when `type` is `"+destinationOtlp+"`, and must not be set otherwise. "+
								"Any change to this block replaces the metric stream.",
							map[string]*schema.Schema{
								"endpoint": {
									Type:        schema.TypeString,
									Required:    true,
									ForceNew:    true,
									Description: "The URL of the OTLP endpoint.",
								},
								"protocol": {
									Type:         schema.TypeString,
									Optional:     true,
									Computed:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringInSlice(otlpProtocolValues, false),
									Description:  "The protocol used to send metrics. One of " + strings.Join(otlpProtocolValues, ", ") + ".",
								},
								"auth_type": {
									Type:         schema.TypeString,
									Optional:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringInSlice(otlpAuthTypeValues, false),
									Description: "How `api_key` is sent to the endpoint. One of " + strings.Join(otlpAuthTypeValues, ", ") + ". " +
										"For `basic`, set the key in the `username:password` format.",
								},
								"auth_header_name": {
									Type:        schema.TypeString,
									Optional:    true,
									ForceNew:    true,
									Description: "The name of the HTTP header that carries the key. Use it with `auth_type` set to `api_key`, for example `api-key` for New Relic.",
								},
								"provider": {
									Type:         schema.TypeString,
									Optional:     true,
									ForceNew:     true,
									ValidateFunc: validation.StringInSlice(otlpProviderValues, false),
									Description:  "The vendor of the OTLP endpoint. One of " + strings.Join(otlpProviderValues, ", ") + ".",
								},
							},
						),
						blockCloudWatch: destinationBlock(
							blockCloudWatch,
							"Configuration for the CloudWatch destination. Required when `type` is `"+destinationCloudWatch+"`, and must not be set otherwise. "+
								"Any change to this block replaces the metric stream.",
							map[string]*schema.Schema{
								"region": {
									Type:        schema.TypeString,
									Required:    true,
									ForceNew:    true,
									Description: "The AWS commercial region of the CloudWatch endpoint, for example `us-east-1`.",
								},
							},
						),
					},
				},
			},
			"created_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ISO 8601 timestamp when the metric stream was created.",
			},
			"updated_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ISO 8601 timestamp when the metric stream was last updated.",
			},
		},
	}
}

// destinationBlock returns the block of one destination, with the shared secret fields added to its own fields.
//
// The blocks do not use `ExactlyOneOf`. The SDK treats an unused block as set (an empty list is not null)
// when it generates configuration for an import, so it removes the block that is in use.
// `validateDestination` checks that exactly one block is set instead.
func destinationBlock(block, description string, fields map[string]*schema.Schema) *schema.Schema {
	maps.Copy(fields, apiKeyFields(block))

	return &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		ForceNew:    true,
		MaxItems:    1,
		Description: description,
		Elem:        &schema.Resource{Schema: fields},
	}
}

// apiKeyFields returns the secret fields that every destination block shares.
//
// Though the key is required for API, its not mentioned here. So a generated config stay valid.
// `validateDestination` requires a key only when the stream is created or replaced.
func apiKeyFields(block string) map[string]*schema.Schema {
	path := func(field string) string { return destinationFieldPath(block, field) }

	return map[string]*schema.Schema{
		"api_key": {
			Type:      schema.TypeString,
			Optional:  true,
			Sensitive: true,
			ForceNew:  true,
			Description: "The API key of the destination. Set either `api_key` or `api_key_wo`. " +
				"A key is required when the metric stream is created or the destination changes. " +
				"The API never returns this value. Changing it replaces the metric stream. " +
				"**Note:** For better security, consider using `api_key_wo` instead to prevent storing the key in Terraform state.",
			DiffSuppressFunc: suppressSecretDiffAfterImport,
			ConflictsWith:    []string{path("api_key_wo")},
		},
		"api_key_wo": {
			Type:      schema.TypeString,
			Optional:  true,
			WriteOnly: true,
			Sensitive: true,
			Description: "The API key of the destination (write-only). Set either `api_key` or `api_key_wo`, and set `api_key_wo_version` with it. " +
				"This value is only available during resource creation, and is **not** stored in Terraform state. " +
				"To use a new key, update the `api_key_wo_version` attribute, which replaces the metric stream.",
			ConflictsWith: []string{path("api_key")},
			RequiredWith:  []string{path("api_key_wo_version")},
		},
		"api_key_wo_version": {
			Type:     schema.TypeInt,
			Optional: true,
			ForceNew: true,
			Description: "Version number for the key. Required when `api_key_wo` is set. " +
				"Update this value to use a new `api_key_wo`. Changing it replaces the metric stream.",
			DiffSuppressFunc: suppressSecretDiffAfterImport,
			RequiredWith:     []string{path("api_key_wo")},
		},
	}
}

// destinationFieldPath returns the path of a field in a destination configuration block,
// for example "destination.0.otlp_configuration.0.endpoint".
func destinationFieldPath(block, field string) string {
	return destinationBlockPath(block) + ".0." + field
}

// destinationBlockPath returns the path of a destination configuration block,
// for example "destination.0.otlp_configuration".
func destinationBlockPath(block string) string {
	return "destination.0." + block
}

// suppressSecretDiffAfterImport hides the diff of a secret that the API never returns.
// After an import the state holds no secret. Without this, the configured secret
// would force the imported stream to be replaced.
func suppressSecretDiffAfterImport(_, oldValue, _ string, data *schema.ResourceData) bool {
	return data.Id() != "" && (oldValue == "" || oldValue == "0")
}

// validateDestination checks that exactly one configuration block is set, and that it matches `destination.type`.
// It also requires an API key when the key is sent to the API.
func validateDestination(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	if !diff.NewValueKnown("destination.0.type") {
		return nil
	}

	destinationType, _ := diff.Get("destination.0.type").(string)

	block, ok := destinationTypeBlocks[destinationType]
	if !ok {
		// The validation of `type` reports an unsupported type.
		return nil
	}

	if !hasDiffBlock(diff, block) {
		return missingBlockError(destinationType, block)
	}

	for _, other := range destinationBlocks {
		if other != block && hasDiffBlock(diff, other) {
			return unexpectedBlockError(destinationType, other)
		}
	}

	// The key is sent only when the stream is created, or replaced because the destination changed.
	// An imported stream that does not change keeps a configuration without a key, which is also
	// what `-generate-config-out` writes.
	if diff.Id() == "" || diff.HasChange("destination") {
		return validateAPIKey(diff.GetRawConfig(), block)
	}

	return nil
}

// validateAPIKey checks that the destination block sets `api_key` or `api_key_wo`.
// It reads the raw configuration, because a write-only value is not in the plan.
// An unknown key can still resolve to a value, so only a null key counts as not set.
func validateAPIKey(rawConfig cty.Value, block string) error {
	destination := value.FirstBlock(value.Attr(rawConfig, "destination"))
	configuration := value.FirstBlock(value.Attr(destination, block))

	// The check for the block reports a missing block.
	if !value.IsSet(configuration) {
		return nil
	}

	for _, name := range []string{"api_key", "api_key_wo"} {
		if !value.Attr(configuration, name).IsNull() {
			return nil
		}
	}

	return fmt.Errorf("destination.%s must set one of `api_key`, `api_key_wo`, but sets none", block)
}

func hasDiffBlock(diff *schema.ResourceDiff, block string) bool {
	blocks, _ := diff.Get(destinationBlockPath(block)).([]interface{})

	return len(blocks) > 0
}

func createMetricStream(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPIV3()

	request, err := expandMetricStreamCreate(data)
	if err != nil {
		return diag.FromErr(err)
	}

	response, err := api.MetricStreams.Create(ctx, request)
	if err != nil {
		return diag.FromErr(err)
	}

	stream, err := normalize(
		response.GetDatadogMetricStream(),
		response.GetOtlpMetricStream(),
		response.GetCloudWatchMetricStream(),
	)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(stream.id)

	return readMetricStream(ctx, data, meta)
}

func readMetricStream(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPIV3()

	response, err := api.MetricStreams.Get(ctx, data.Id())
	if err != nil {
		return internalError.HandleReadAPIError("auth0_metric_stream", data, err)
	}

	stream, err := normalize(
		response.GetDatadogMetricStream(),
		response.GetOtlpMetricStream(),
		response.GetCloudWatchMetricStream(),
	)
	if err != nil {
		return diag.FromErr(err)
	}

	return diag.FromErr(flattenMetricStream(data, stream))
}

func updateMetricStream(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPIV3()

	request := expandMetricStreamUpdate(data)

	// An empty PATCH is accepted by the API and only moves `updated_at`, so skip it.
	if request.Name != nil || request.Status != nil || request.Subscriptions != nil {
		if _, err := api.MetricStreams.Update(ctx, data.Id(), request); err != nil {
			return diag.FromErr(internalError.HandleAPIError(data, err))
		}
	}

	return readMetricStream(ctx, data, meta)
}

func deleteMetricStream(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPIV3()

	if err := api.MetricStreams.Delete(ctx, data.Id()); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	return nil
}
