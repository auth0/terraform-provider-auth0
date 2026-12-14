package organizationtemplate

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/auth0/go-auth0/v3/management"
	managementv3client "github.com/auth0/go-auth0/v3/management/client"
	"github.com/auth0/go-auth0/v3/management/core"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

const (
	resourceType = "auth0_organization_template"

	// The largest page size that the list endpoint returns.
	maxPageSize        = 10
	maxDiscoveryValues = 2
)

var (
	organizationDeletionBehaviors = internalSchema.ToStrSlice(
		management.OrganizationDeletionBehaviorEnumAllow,
		management.OrganizationDeletionBehaviorEnumAllowIfEmpty,
	)
	connectionDeletionBehaviors = internalSchema.ToStrSlice(
		management.ConnectionDeletionBehaviorEnumAllow,
		management.ConnectionDeletionBehaviorEnumAllowIfEmpty,
	)
	allowedStrategies = internalSchema.ToStrSlice(
		management.OrganizationTemplateAllowedStrategyEnumAdfs,
		management.OrganizationTemplateAllowedStrategyEnumGoogleApps,
		management.OrganizationTemplateAllowedStrategyEnumOidc,
		management.OrganizationTemplateAllowedStrategyEnumOkta,
		management.OrganizationTemplateAllowedStrategyEnumPingfederate,
		management.OrganizationTemplateAllowedStrategyEnumSamlp,
		management.OrganizationTemplateAllowedStrategyEnumWaad,
	)
	thirdPartyClientAccessDefaultValues = internalSchema.ToStrSlice(
		management.OrganizationTemplateThirdPartyClientAccessDefaultValueEnumBlock,
	)
	thirdPartyClientAccessValues = internalSchema.ToStrSlice(
		management.OrganizationTemplateThirdPartyClientAccessEnumAllow,
		management.OrganizationTemplateThirdPartyClientAccessEnumBlock,
	)
)

// NewResource will return a new auth0_organization_template resource.
func NewResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: createOrganizationTemplate,
		ReadContext:   readOrganizationTemplate,
		UpdateContext: updateOrganizationTemplate,
		DeleteContext: deleteOrganizationTemplate,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "With this resource, you can manage organization templates. An organization template holds " +
			"the template settings that organizations use. (EA only)",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 100),
				Description:  "The name of the organization template. It must be 1 to 100 characters long.",
			},
			"is_default": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Whether this template is the default template of the tenant. " +
					"Only one template can be the default. Defaults to `false`.",
			},
			"organization_deletion_behavior": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice(organizationDeletionBehaviors, false),
				Description: "Whether organizations that use this template can be deleted. " +
					"Possible values: " + strings.Join(organizationDeletionBehaviors, ", "),
			},
			"connection_deletion_behavior": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice(connectionDeletionBehaviors, false),
				Description: "Whether connections can be deleted. Defaults to `allow`. " +
					"Possible values: " + strings.Join(connectionDeletionBehaviors, ", "),
			},
			"enforce_permission_ceiling": {
				Type:     schema.TypeBool,
				Required: true,
				Description: "Whether to enforce the permission ceiling for organizations " +
					"that use this template.",
			},
			"enforce_self_assignment_restriction": {
				Type:     schema.TypeBool,
				Required: true,
				Description: "Whether to enforce the self-assignment restriction for organizations " +
					"that use this template.",
			},
			"connection_profile_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The ID of the connection profile to apply.",
			},
			"user_attribute_profile_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The ID of the user attribute profile to apply.",
			},
			"invitation_landing_client_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The ID of the client used for the invitation landing page.",
			},
			"allowed_strategies": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice(allowedStrategies, false),
				},
				Description: "The enterprise connection strategies that can be used. Defaults to an empty set. " +
					"Possible values: " + strings.Join(allowedStrategies, ", "),
			},
			"admin_roles_assignment": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 10,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Description: "The IDs of the tenant roles assigned to the user who creates an organization " +
					"with this template. It accepts up to 10 roles. Defaults to an empty set.",
			},
			"use_for_organization_discovery": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Description: "The settings for the use of organization discovery. " +
					"Defaults to `default_value: false` and `allowed_values: [false]`.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"default_value": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "The default value.",
						},
						"allowed_values": {
							Type:        schema.TypeSet,
							Required:    true,
							MaxItems:    maxDiscoveryValues,
							Elem:        &schema.Schema{Type: schema.TypeBool},
							Description: "The values that can be chosen. Possible values: `true`, `false`.",
						},
					},
				},
			},
			"third_party_client_access": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Description: "The settings for the access of third-party clients. " +
					"Defaults to `default_value: block` and `allowed_values: [block]`.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"default_value": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice(thirdPartyClientAccessDefaultValues, false),
							Description:  "The default value. Possible value: " + strings.Join(thirdPartyClientAccessDefaultValues, ", "),
						},
						"allowed_values": {
							Type:     schema.TypeSet,
							Required: true,
							MinItems: 1,
							Elem: &schema.Schema{
								Type:         schema.TypeString,
								ValidateFunc: validation.StringInSlice(thirdPartyClientAccessValues, false),
							},
							Description: "The values that can be chosen. Possible values: " + strings.Join(thirdPartyClientAccessValues, ", "),
						},
					},
				},
			},
			"created_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date and time when the template was created.",
			},
			"updated_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The date and time when the template was last updated.",
			},
		},
	}
}

func createOrganizationTemplate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()
	rawConfig := data.GetRawConfig()

	template, err := apiv3.OrganizationTemplates.Create(ctx, expandOrganizationTemplateCreate(rawConfig))
	if err != nil {
		var conflict *management.ConflictError
		if !errors.As(err, &conflict) {
			return diag.FromErr(err)
		}

		// The name is already in use. Look up the template to point the user to it.
		name := rawConfig.GetAttr("name").AsString()

		existing, lookupErr := findOrganizationTemplateByName(ctx, apiv3, name)
		if lookupErr != nil {
			return append(diag.FromErr(err), diag.FromErr(lookupErr)...)
		}
		if existing == nil {
			return diag.FromErr(err)
		}

		return existingOrganizationTemplateDiagnostics(existing)
	}

	data.SetId(template.GetID())

	return readOrganizationTemplate(ctx, data, meta)
}

func readOrganizationTemplate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	template, err := apiv3.OrganizationTemplates.Get(ctx, data.Id())
	if err != nil {
		return internalError.HandleReadAPIError(resourceType, data, err)
	}

	return diag.FromErr(flattenOrganizationTemplate(data, template))
}

func updateOrganizationTemplate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	request := expandOrganizationTemplateUpdate(data)

	if _, err := apiv3.OrganizationTemplates.Update(ctx, data.Id(), request); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	return readOrganizationTemplate(ctx, data, meta)
}

// The Management API has no endpoint to delete an organization template yet, so the
// template stays in Auth0 and only leaves the Terraform state.
func deleteOrganizationTemplate(_ context.Context, data *schema.ResourceData, _ interface{}) diag.Diagnostics {
	warning := diag.Diagnostic{
		Severity: diag.Warning,
		Summary:  "Organization template was not deleted",
		Detail: fmt.Sprintf(
			"The Management API has no endpoint to delete organization templates. The template %q (%s) "+
				"was removed from the Terraform state only. It still exists in Auth0 and counts toward "+
				"the limit of templates of the tenant.",
			data.Get("name").(string),
			data.Id(),
		),
	}

	data.SetId("")

	return diag.Diagnostics{warning}
}

// existingOrganizationTemplateDiagnostics returns the error for a name that another template
// already uses. It lists the ways to continue.
func existingOrganizationTemplateDiagnostics(existing *management.OrganizationTemplate) diag.Diagnostics {
	return diag.Diagnostics{{
		Severity: diag.Error,
		Summary:  "An organization template with this name already exists",
		Detail: fmt.Sprintf(
			"The name %q is used by the template %s. Template names are unique in a tenant, and the "+
				"Management API cannot delete templates.\n\n"+
				"To continue, do one of the following:\n\n"+
				"1. Change the `name` argument to a value that is not in use.\n\n"+
				"2. To manage the existing template with Terraform:\n"+
				"   a. Import it into the state:\n"+
				"      terraform import auth0_organization_template.<resource_name> %s\n"+
				"      Or use an import block:\n"+
				"      import {\n"+
				"        to = auth0_organization_template.<resource_name>\n"+
				"        id = %q\n"+
				"      }\n"+
				"   b. Run `terraform plan` and check the changes. The import keeps the current settings, and "+
				"the plan shows how they differ from your configuration.\n"+
				"   c. Run `terraform apply` to update the template with your configuration.\n\n"+
				"To only read the existing template: use the `auth0_organization_template` data source "+
				"with `template_id = %q` and remove this resource.",
			existing.GetName(),
			existing.GetID(),
			existing.GetID(),
			existing.GetID(),
			existing.GetID(),
		),
	}}
}

// findOrganizationTemplateByName looks for a template with exactly the given name.
// The list endpoint has no filter, so it reads the pages until the name is found.
func findOrganizationTemplateByName(
	ctx context.Context,
	apiv3 *managementv3client.Management,
	name string,
) (*management.OrganizationTemplate, error) {
	take := maxPageSize

	page, err := apiv3.OrganizationTemplates.List(ctx, &management.ListOrganizationTemplatesRequestParameters{Take: &take})
	if err != nil {
		return nil, err
	}

	for {
		for _, template := range page.Results {
			if template.GetName() == name {
				return template, nil
			}
		}

		if page.RawResponse.Done {
			return nil, nil
		}

		page, err = page.GetNextPage(ctx)
		if page == nil && err == nil {
			return nil, nil
		}
		if err != nil {
			if errors.Is(err, core.ErrNoPages) {
				return nil, nil
			}

			return nil, err
		}
	}
}
