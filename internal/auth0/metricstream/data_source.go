package metricstream

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

// NewDataSource returns the auth0_metric_stream data source.
func NewDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readMetricStreamForDataSource,
		Description: "Data source to retrieve a specific Auth0 Metric Stream by `id`. Metric Streams are in Early Access.",
		Schema:      dataSourceSchema(),
	}
}

func dataSourceSchema() map[string]*schema.Schema {
	dataSourceSchema := internalSchema.TransformResourceToDataSource(NewResource().Schema)

	// The API never returns the secrets, so the data source has no secret fields.
	destination, ok := dataSourceSchema["destination"].Elem.(*schema.Resource)
	if ok {
		for _, block := range destinationBlocks {
			blockResource, ok := destination.Schema[block].Elem.(*schema.Resource)
			if !ok {
				continue
			}

			delete(blockResource.Schema, "api_key")
			delete(blockResource.Schema, "api_key_wo")
			delete(blockResource.Schema, "api_key_wo_version")
		}
	}

	dataSourceSchema["id"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "The ID of the metric stream.",
	}

	return dataSourceSchema
}

func readMetricStreamForDataSource(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPIV3()

	id := data.Get("id").(string)
	data.SetId(id)

	response, err := api.MetricStreams.Get(ctx, id)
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

	return diag.FromErr(flattenMetricStream(data, stream))
}
