package organizationtemplate

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

// NewDataSource will return a new auth0_organization_template data source.
func NewDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readOrganizationTemplateForDataSource,
		Description: "Data source to retrieve a specific Auth0 organization template by `template_id`. (EA only)",
		Schema:      dataSourceSchema(),
	}
}

func dataSourceSchema() map[string]*schema.Schema {
	dataSourceSchema := internalSchema.TransformResourceToDataSource(NewResource().Schema)
	dataSourceSchema["template_id"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "The ID of the organization template.",
	}

	return dataSourceSchema
}

func readOrganizationTemplateForDataSource(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	template, err := apiv3.OrganizationTemplates.Get(ctx, data.Get("template_id").(string))
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(template.GetID())

	return diag.FromErr(flattenOrganizationTemplate(data, template))
}
