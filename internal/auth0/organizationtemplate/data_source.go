package organizationtemplate

import (
	"context"
	"fmt"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

// NewDataSource will return a new auth0_organization_template data source.
func NewDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readOrganizationTemplateForDataSource,
		Description: "Data source to retrieve an Auth0 organization template, by its `template_id` or by the " +
			"`organization_id` of the organization that uses it. The default template of the tenant is not " +
			"returned by `organization_id`. (EA only)",
		Schema: dataSourceSchema(),
	}
}

func dataSourceSchema() map[string]*schema.Schema {
	dataSourceSchema := internalSchema.TransformResourceToDataSource(NewResource().Schema)
	dataSourceSchema["template_id"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Computed:     true,
		ExactlyOneOf: []string{"template_id", "organization_id"},
		Description:  "The ID of the organization template. Set either `template_id` or `organization_id`.",
	}
	dataSourceSchema["organization_id"] = &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		ExactlyOneOf: []string{"template_id", "organization_id"},
		Description: "The ID of an organization. The data source returns the template that is assigned to it. " +
			"Set either `template_id` or `organization_id`.",
	}

	return dataSourceSchema
}

func readOrganizationTemplateForDataSource(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	var (
		template *management.OrganizationTemplate
		err      error
	)

	if organizationID, ok := data.GetOk("organization_id"); ok {
		template, err = apiv3.Organizations.OrganizationTemplate.Get(ctx, organizationID.(string))
		if internalError.IsStatusNotFound(err) {
			return diag.FromErr(fmt.Errorf("no organization template is assigned to the organization %q", organizationID))
		}
	} else {
		template, err = apiv3.OrganizationTemplates.Get(ctx, data.Get("template_id").(string))
	}
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(template.GetID())

	if err := data.Set("template_id", template.GetID()); err != nil {
		return diag.FromErr(err)
	}

	return diag.FromErr(flattenOrganizationTemplate(data, template))
}
