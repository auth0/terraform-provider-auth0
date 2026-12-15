package connection

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

// NewConnectionProfileDataSource will return a new auth0_connection_profile data source.
func NewConnectionProfileDataSource() *schema.Resource {
	// The transform needs a map, so each schema is put in one and read out by key below.
	resourceBlocks := internalSchema.TransformResourceToDataSource(map[string]*schema.Schema{
		"provisioning":          provisioningSchema("provisioning", "The provisioning settings of the connection profile."),
		"domain_aliases_config": domainAliasesConfigSchema(),
	})

	return &schema.Resource{
		ReadContext: readConnectionProfileDataSource,
		Description: "Retrieve information about an Auth0 connection profile.",
		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "ID of the connection profile.",
			},
			"name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Name of the connection profile.",
			},
			"organization": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Organization associated with the connection profile.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"show_as_button": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Whether to show organization as a button.",
						},
						"assign_membership_on_login": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Whether to assign membership on login.",
						},
					},
				},
			},
			"connection_name_prefix_template": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Template for generating connection names from the profile.",
			},
			"enabled_features": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Description: "List of enabled features for the connection profile.",
			},
			"connection_config": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Connection configuration for the profile.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{},
				},
			},
			"strategy_overrides": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Strategy overrides for the connection profile.",
				Elem: &schema.Resource{
					Schema: internalSchema.TransformResourceToDataSource(strategyOverridesSchema()),
				},
			},
			"provisioning":          resourceBlocks["provisioning"],
			"domain_aliases_config": resourceBlocks["domain_aliases_config"],
			"cross_app_access_resource_app": {
				Type:     schema.TypeList,
				Computed: true,
				Description: "Configures the connection profile as a Cross-App Access (XAA) resource application. Note: " +
					"this is distinct from, and unrelated to, `cross_app_access_resource_app` on `auth0_connection`, which " +
					"uses a flat `status` string rather than this nested `status` block.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "The Cross App Access resource app status configuration.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"default_value": {
										Type:        schema.TypeString,
										Computed:    true,
										Description: "Default status value for organizations that don't have an explicit override.",
									},
									"allowed_values": {
										Type:        schema.TypeList,
										Computed:    true,
										Elem:        &schema.Schema{Type: schema.TypeString},
										Description: "Status values organizations are allowed to set.",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func readConnectionProfileDataSource(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiV3 := meta.(*config.Config).GetAPIV3()

	profileID := data.Get("id").(string)

	profile, err := apiV3.ConnectionProfiles.Get(ctx, profileID)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(profile.GetID())

	if err := flattenConnectionProfile(data, profile); err != nil {
		return diag.FromErr(err)
	}

	return nil
}
