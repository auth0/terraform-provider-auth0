package connection

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/auth0/go-auth0/v3/management"
	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
	internalSchema "github.com/auth0/terraform-provider-auth0/internal/schema"
)

// crossAppAccessResourceAppStatusValues are the only values the Auth0 API's
// `cross_app_access_resource_app.status` enum currently accepts.
var crossAppAccessResourceAppStatusValues = []string{"enabled", "disabled"}

const minimumScimTokenExpiry = 900

var (
	enabledFeaturesValues = internalSchema.ToStrSlice(
		management.EnabledFeaturesEnumSCIM,
		management.EnabledFeaturesEnumUniversalLogout,
		management.EnabledFeaturesEnumDirectorySync,
	)

	scimTokenScopes = internalSchema.ToStrSlice(
		management.ConnectionProfileProvisioningSCIMTokenScopeEnumGetUsers,
		management.ConnectionProfileProvisioningSCIMTokenScopeEnumPostUsers,
		management.ConnectionProfileProvisioningSCIMTokenScopeEnumPatchUsers,
		management.ConnectionProfileProvisioningSCIMTokenScopeEnumDeleteUsers,
		management.ConnectionProfileProvisioningSCIMTokenScopeEnumPutUsers,
	)

	domainVerificationValues = internalSchema.ToStrSlice(
		management.ConnectionProfileDomainAliasesConfigDomainVerificationEnumNone,
		management.ConnectionProfileDomainAliasesConfigDomainVerificationEnumOptional,
		management.ConnectionProfileDomainAliasesConfigDomainVerificationEnumRequired,
	)
)

// NewConnectionProfileResource will return a new auth0_connection_profile resource.
func NewConnectionProfileResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: createConnectionProfile,
		ReadContext:   readConnectionProfile,
		UpdateContext: updateConnectionProfile,
		DeleteContext: deleteConnectionProfile,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description:   "Manage Auth0 connection profiles. Connection profiles allow you to store configuration templates for connections.",
		CustomizeDiff: validateConnectionProfileCrossAppAccessResourceApp,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Name of the connection profile.",
			},
			"organization": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Description: "Organization associated with the connection profile.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"show_as_button": {
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
							Description: "Whether to show organization as a button.",
						},
						"assign_membership_on_login": {
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
							Description: "Whether to assign membership on login.",
						},
					},
				},
			},
			"connection_name_prefix_template": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "con-{org_id}-",
				Description: "Template for generating connection names from the profile.",
			},
			"enabled_features": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice(enabledFeaturesValues, false),
				},
				Description: "List of enabled features for the connection profile." + internalSchema.PossibleValues(enabledFeaturesValues),
			},
			"provisioning":          provisioningSchema("provisioning", "The provisioning settings of the connection profile."),
			"domain_aliases_config": domainAliasesConfigSchema(),
			"connection_config": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Description: "Connection configuration for the profile.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{},
				},
			},
			"strategy_overrides": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Description: "Strategy overrides for the connection profile.",
				Elem: &schema.Resource{
					Schema: strategyOverridesSchema(),
				},
			},
			"cross_app_access_resource_app": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Description: "Configures the connection profile as a Cross-App Access (XAA) resource application, " +
					"controlling whether organization admins may enable XAA on their identity providers. Requires the " +
					"`my_orgs_cross_app_access_resource_app` tenant flag to be enabled (EA only). Note: this is distinct " +
					"from, and unrelated to, `cross_app_access_resource_app` on `auth0_connection`, which uses a flat " +
					"`status` string rather than this nested `status` block.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:        schema.TypeList,
							Required:    true,
							MaxItems:    1,
							Description: "The Cross App Access resource app status configuration.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"default_value": {
										Type:         schema.TypeString,
										Required:     true,
										ValidateFunc: validation.StringInSlice(crossAppAccessResourceAppStatusValues, false),
										Description:  "Default status value for organizations that don't have an explicit override. Either `enabled` or `disabled`.",
									},
									"allowed_values": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Schema{
											Type:         schema.TypeString,
											ValidateFunc: validation.StringInSlice(crossAppAccessResourceAppStatusValues, false),
										},
										Description: "Status values organizations are allowed to set. When specified, must contain " +
											"both \"enabled\" and \"disabled\" — the API enforces a minimum of 2 unique values drawn " +
											"from a 2-value enum, so any non-empty list must be the full pair. Omit entirely to leave it unrestricted.",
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

func validateConnectionProfileCrossAppAccessResourceApp(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	rawAllowedValues, ok := diff.GetOk("cross_app_access_resource_app.0.status.0.allowed_values")
	if !ok {
		return nil
	}

	allowedValues, ok := rawAllowedValues.([]interface{})
	if !ok || len(allowedValues) == 0 {
		return nil
	}

	seen := make(map[string]bool, len(allowedValues))
	for _, rawValue := range allowedValues {
		if str, ok := rawValue.(string); ok {
			seen[str] = true
		}
	}

	if len(allowedValues) != len(crossAppAccessResourceAppStatusValues) || !seen["enabled"] || !seen["disabled"] {
		return fmt.Errorf(
			"cross_app_access_resource_app.0.status.0.allowed_values must contain exactly %v: "+
				"the Auth0 API enforces a minimum of 2 unique values drawn from a 2-value enum, so any "+
				"non-empty list must include both values. Omit allowed_values entirely to leave it unrestricted",
			crossAppAccessResourceAppStatusValues,
		)
	}

	return nil
}

// strategyOverridesSchema returns the schema of every strategy override of a connection profile.
func strategyOverridesSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"pingfederate": strategyOverrideSchema("pingfederate"),
		"ad":           strategyOverrideSchema("ad"),
		"adfs":         strategyOverrideSchema("adfs"),
		"waad":         strategyOverrideSchema("waad"),
		"google_apps":  strategyOverrideSchema("google_apps"),
		"okta":         strategyOverrideSchema("okta"),
		"oidc":         strategyOverrideSchema("oidc"),
		"samlp":        strategyOverrideSchema("samlp"),
	}
}

func strategyOverrideSchema(strategy string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MaxItems:    1,
		Description: "Strategy override configuration.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"enabled_features": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: validation.StringInSlice(enabledFeaturesValues, false),
					},
					Description: "Enabled features for the strategy override." + internalSchema.PossibleValues(enabledFeaturesValues),
				},
				"connection_config": {
					Type:        schema.TypeList,
					Optional:    true,
					Computed:    true,
					MaxItems:    1,
					Description: "Connection config for the strategy override.",
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{},
					},
				},
				"provisioning": provisioningSchema(
					"strategy_overrides.0."+strategy+".0.provisioning",
					"The provisioning settings for the strategy override.",
				),
			},
		},
	}
}

// provisioningSchema returns the schema of a provisioning block. The root of the profile and every
// strategy override use it. The path is the attribute path of the block, which the AtLeastOneOf
// check of its sub-blocks needs.
func provisioningSchema(path string, description string) *schema.Schema {
	atLeastOneOf := []string{path + ".0.scim", path + ".0.google_workspace"}

	return &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MaxItems:    1,
		Description: description,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"scim": {
					Type:         schema.TypeList,
					Optional:     true,
					MaxItems:     1,
					AtLeastOneOf: atLeastOneOf,
					Description:  "The SCIM provisioning settings.",
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"tokens": {
								Type:        schema.TypeList,
								Required:    true,
								MaxItems:    1,
								Description: "The settings of the SCIM tokens.",
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"scopes": {
											Type:     schema.TypeSet,
											Required: true,
											MinItems: 1,
											Elem: &schema.Schema{
												Type:         schema.TypeString,
												ValidateFunc: validation.StringInSlice(scimTokenScopes, false),
											},
											Description: "The scopes that the SCIM tokens get." + internalSchema.PossibleValues(scimTokenScopes),
										},
										"default_expiry": {
											Type:         schema.TypeInt,
											Optional:     true,
											ValidateFunc: validation.IntAtLeast(minimumScimTokenExpiry),
											Description:  "The default expiry of the SCIM tokens, in seconds. The minimum is 900.",
										},
										"max_allowed_expiry": {
											Type:         schema.TypeInt,
											Optional:     true,
											ValidateFunc: validation.IntAtLeast(minimumScimTokenExpiry),
											Description:  "The maximum expiry of the SCIM tokens, in seconds. The minimum is 900.",
										},
									},
								},
							},
						},
					},
				},
				"google_workspace": {
					Type:         schema.TypeList,
					Optional:     true,
					MaxItems:     1,
					AtLeastOneOf: atLeastOneOf,
					Description:  "The Google Workspace provisioning settings.",
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"sync_users": {
								Type:        schema.TypeBool,
								Required:    true,
								Description: "Whether to sync the users of Google Workspace.",
							},
						},
					},
				},
			},
		},
	}
}

func domainAliasesConfigSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Description: "The domain aliases settings of the connection profile. (EA only)",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"domain_verification": {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(domainVerificationValues, false),
					Description:  "How the domains of the aliases are verified." + internalSchema.PossibleValues(domainVerificationValues),
				},
			},
		},
	}
}

func createConnectionProfile(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiV3 := meta.(*config.Config).GetAPIV3()

	profile := expandConnectionProfile(data)

	response, err := apiV3.ConnectionProfiles.Create(ctx, profile)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(response.GetID())

	return readConnectionProfile(ctx, data, meta)
}

func readConnectionProfile(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiV3 := meta.(*config.Config).GetAPIV3()

	response, err := apiV3.ConnectionProfiles.Get(ctx, data.Id())
	if err != nil {
		return internalError.HandleReadAPIError("auth0_connection_profile", data, err)
	}

	result := multierror.Append(
		flattenConnectionProfile(data, response),
	)

	return diag.FromErr(result.ErrorOrNil())
}

func updateConnectionProfile(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiV3 := meta.(*config.Config).GetAPIV3()

	profile := expandConnectionProfileForUpdate(data)

	_, err := apiV3.ConnectionProfiles.Update(ctx, data.Id(), profile)
	if err != nil {
		return diag.FromErr(err)
	}

	return readConnectionProfile(ctx, data, meta)
}

func deleteConnectionProfile(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	apiV3 := meta.(*config.Config).GetAPIV3()

	err := apiV3.ConnectionProfiles.Delete(ctx, data.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	return nil
}
