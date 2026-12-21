package organizationtemplate

import (
	"context"

	"github.com/auth0/go-auth0/v3/management"
	managementv3client "github.com/auth0/go-auth0/v3/management/client"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
)

// NewOrganizationsDataSource will return a new auth0_organization_template_organizations data source.
func NewOrganizationsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readOrganizationTemplateOrganizationsForDataSource,
		Description: "Data source to retrieve the IDs of the organizations that use an organization template. " +
			"It returns the organizations that are assigned the template. (EA only)",
		Schema: map[string]*schema.Schema{
			"template_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The ID of the organization template.",
			},
			"organization_ids": {
				Type:        schema.TypeList,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "The IDs of the organizations that are assigned the template.",
			},
		},
	}
}

func readOrganizationTemplateOrganizationsForDataSource(
	ctx context.Context,
	data *schema.ResourceData,
	meta interface{},
) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	templateID := data.Get("template_id").(string)

	organizationIDs, err := fetchAllTemplateOrganizationIDs(ctx, apiv3, templateID)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(templateID)

	return diag.FromErr(data.Set("organization_ids", organizationIDs))
}

func fetchAllTemplateOrganizationIDs(
	ctx context.Context,
	apiv3 *managementv3client.Management,
	templateID string,
) ([]string, error) {
	take := maxPageSize
	organizationIDs := []string{}

	page, err := apiv3.OrganizationTemplates.ListOrganizations(
		ctx,
		templateID,
		&management.ListTemplateOrganizationsRequestParameters{Take: &take},
	)
	if err != nil {
		return nil, err
	}

	iterator := page.Iterator()
	for iterator.Next(ctx) {
		organizationIDs = append(organizationIDs, iterator.Current().GetID())
	}
	if err := iterator.Err(); err != nil {
		return nil, err
	}

	return organizationIDs, nil
}
