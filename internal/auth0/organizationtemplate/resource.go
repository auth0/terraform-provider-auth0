package organizationtemplate

import (
	"context"

	"github.com/auth0/go-auth0/v3/management"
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

	// The note for an argument or block that the API sets when it is not given.
	removalKeepsValueNote = " Removing it from the configuration keeps the current value."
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
				Description:  "The name of the organization template. It must be unique for each template, and 1 to 100 characters long.",
			},
			"is_default": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Whether this template is the default template of the tenant. " +
					"Only one template can be the default, so set it to `true` on one template only. " +
					"Defaults to `false`.",
			},
			"organization_deletion_behavior": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice(organizationDeletionBehaviors, false),
				Description: "Whether organizations that use this template can be deleted." +
					internalSchema.PossibleValues(organizationDeletionBehaviors),
			},
			"connection_deletion_behavior": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice(connectionDeletionBehaviors, false),
				Description: "Whether connections can be deleted. Defaults to `allow`." + removalKeepsValueNote +
					internalSchema.PossibleValues(connectionDeletionBehaviors),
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
				Description: "The enterprise connection strategies that can be used. Defaults to an empty set." +
					internalSchema.PossibleValues(allowedStrategies),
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
					"Defaults to `default_value: false` and `allowed_values: [false]`." + removalKeepsValueNote,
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
					"Defaults to `default_value: block` and `allowed_values: [block]`." + removalKeepsValueNote,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"default_value": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice(thirdPartyClientAccessDefaultValues, false),
							Description:  "The default value." + internalSchema.PossibleValues(thirdPartyClientAccessDefaultValues),
						},
						"allowed_values": {
							Type:     schema.TypeSet,
							Required: true,
							MinItems: 1,
							Elem: &schema.Schema{
								Type:         schema.TypeString,
								ValidateFunc: validation.StringInSlice(thirdPartyClientAccessValues, false),
							},
							Description: "The values that can be chosen." + internalSchema.PossibleValues(thirdPartyClientAccessValues),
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
		return diag.FromErr(err)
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
		return diag.FromErr(err)
	}

	return readOrganizationTemplate(ctx, data, meta)
}

func deleteOrganizationTemplate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiv3 := meta.(*config.Config).GetAPIV3()

	if err := apiv3.OrganizationTemplates.Delete(ctx, data.Id()); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	return nil
}
