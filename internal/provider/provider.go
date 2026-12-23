package provider

import (
	"os"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/auth0/terraform-provider-auth0/internal/ratelimit"
	internalValidation "github.com/auth0/terraform-provider-auth0/internal/validation"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/eventstream"
	userattributeprofile "github.com/auth0/terraform-provider-auth0/internal/auth0/user_attribute_profile"
	"github.com/auth0/terraform-provider-auth0/internal/config"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/networkacl"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/networkaclkey"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/outboundips"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/tokenexchangeprofile"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/flow"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/form"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/selfserviceprofile"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/supplementalsignals"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/auth0/terraform-provider-auth0/internal/auth0/action"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/agent"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/attackprotection"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/branding"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/client"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/clientprofile"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/connection"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/customdomain"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/email"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/encryptionkeymanager"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/experiment"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/experimentfeatureflag"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/experimentsegment"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/guardian"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/hook"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/logstream"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/metricstream"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/organization"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/organizationtemplate"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/page"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/portal"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/prompt"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/ratelimitpolicy"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/resourceserver"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/riskassessment"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/role"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/rule"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/signingkey"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/tenant"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/user"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/workloadidentityissuer"
)

// New returns a *schema.Provider.
func New() *schema.Provider {
	provider := &schema.Provider{
		Schema: map[string]*schema.Schema{
			"domain": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("AUTH0_DOMAIN", nil),
				Description: "Your Auth0 domain name. " +
					"It can also be sourced from the `AUTH0_DOMAIN` environment variable.",
			},
			"audience": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("AUTH0_AUDIENCE", nil),
				Description: "Your Auth0 audience when using a custom domain. " +
					"It can also be sourced from the `AUTH0_AUDIENCE` environment variable.",
			},
			"client_id": {
				Type:          schema.TypeString,
				Optional:      true,
				DefaultFunc:   schema.EnvDefaultFunc("AUTH0_CLIENT_ID", nil),
				ConflictsWith: []string{"api_token"},
				Description: "Your Auth0 client ID. " +
					"It can also be sourced from the `AUTH0_CLIENT_ID` environment variable.",
			},
			"client_secret": {
				Type:          schema.TypeString,
				Optional:      true,
				DefaultFunc:   schema.EnvDefaultFunc("AUTH0_CLIENT_SECRET", nil),
				RequiredWith:  []string{"client_id"},
				ConflictsWith: []string{"api_token", "client_assertion_private_key", "client_assertion_signing_alg"},
				Description: "Your Auth0 client secret. " +
					"It can also be sourced from the `AUTH0_CLIENT_SECRET` environment variable.",
			},
			"client_assertion_private_key": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("AUTH0_CLIENT_ASSERTION_PRIVATE_KEY", nil),
				Description: "The private key used to sign the client assertion JWT. " +
					"It can also be sourced from the `AUTH0_CLIENT_ASSERTION_PRIVATE_KEY` environment variable. ",
				RequiredWith:  []string{"client_assertion_signing_alg", "client_id"},
				ConflictsWith: []string{"api_token", "client_secret"},
			},
			"client_assertion_signing_alg": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("AUTH0_CLIENT_ASSERTION_SIGNING_ALG", nil),
				Description: "The algorithm used to sign the client assertion JWT. " +
					"It can also be sourced from the `AUTH0_CLIENT_ASSERTION_SIGNING_ALG` environment variable. ",
				RequiredWith:  []string{"client_assertion_private_key", "client_id"},
				ConflictsWith: []string{"api_token", "client_secret"},
			},
			"api_token": {
				Type:          schema.TypeString,
				Optional:      true,
				DefaultFunc:   schema.EnvDefaultFunc("AUTH0_API_TOKEN", nil),
				ConflictsWith: []string{"client_id", "client_secret", "client_assertion_private_key", "client_assertion_signing_alg"},
				Description: "Your Auth0 [management api access token]" +
					"(https://auth0.com/docs/security/tokens/access-tokens/management-api-access-tokens). " +
					"It can also be sourced from the `AUTH0_API_TOKEN` environment variable. " +
					"It can be used instead of `client_id` + `client_secret`. " +
					"If both are specified, `api_token` will be used over `client_id` + `client_secret` fields.",
			},
			"debug": {
				Type:     schema.TypeBool,
				Optional: true,
				DefaultFunc: func() (interface{}, error) {
					v := os.Getenv("AUTH0_DEBUG")
					if v == "" {
						return false, nil
					}
					return v == "1" || v == "true" || v == "on", nil
				},
				Description: "Enables HTTP request and response logging when TF_LOG=DEBUG is set. It can also be sourced from the `AUTH0_DEBUG` environment variable.",
			},
			"dynamic_credentials": {
				Type:     schema.TypeBool,
				Optional: true,
				DefaultFunc: func() (interface{}, error) {
					v := os.Getenv("AUTH0_DYNAMIC_CREDENTIALS")
					if v == "" {
						return false, nil
					}
					return v == "1" || v == "true" || v == "on", nil
				},
				Description: "Indicates whether credentials will be dynamically passed to the provider from " +
					"other terraform resources.",
			},
			"cli_login": {
				Type:     schema.TypeBool,
				Optional: true,
				DefaultFunc: func() (interface{}, error) {
					v := os.Getenv("AUTH0_CLI_LOGIN")
					if v == "" {
						return false, nil
					}
					return v == "1" || v == "true" || v == "on", nil
				},
				Description: "While toggled on, the API token gets fetched from the keyring for the given domain",
			},
			"custom_domain_header": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("AUTH0_CUSTOM_DOMAIN_HEADER", nil),
				Description: "When specified, this header is added to requests targeting a set of pre-defined whitelisted URLs " +
					"Global setting overrides all resource specific `custom_domain_header` value",
			},
			"rate_limit": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Description: "Spaces Management API requests to stay within your plan's " +
					"[rate limits](https://auth0.com/docs/troubleshoot/customer-support/operational-policies/rate-limit-policy), " +
					"instead of retrying after `429 Too Many Requests` responses. " +
					"The limits apply to each provider block, including each alias. " +
					"If several runs or provider blocks share a tenant, split the rate and burst between them. " +
					"Can also be set with the `AUTH0_RATE_LIMIT_REQUESTS_PER_SECOND`, `AUTH0_RATE_LIMIT_BURST` and " +
					"`AUTH0_RATE_LIMIT_MAX_WAIT` environment variables, which are ignored when this block is set. " +
					"Without either, requests are not paced.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"requests_per_second": {
							Type:         schema.TypeFloat,
							Required:     true,
							ValidateFunc: validation.FloatBetween(ratelimit.MinRequestsPerSecond, ratelimit.MaxRequestsPerSecond),
							Description:  "Your plan's Management API sustained limit. For example, `2` on the Free plan.",
						},
						"burst": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntBetween(1, ratelimit.MaxBurst),
							Description:  "Your plan's Management API burst limit. Defaults to `requests_per_second`, rounded up.",
						},
						"max_wait": {
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "10m",
							ValidateFunc: internalValidation.IsPositiveDuration,
							Description: "Longest one request may wait for the rate limit before it fails, " +
								"for example `30s` or `10m`. Defaults to `10m`.",
						},
					},
				},
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"auth0_action":                                   action.NewResource(),
			"auth0_agent":                                    agent.NewResource(),
			"auth0_action_module":                            action.NewModuleResource(),
			"auth0_trigger_actions":                          action.NewTriggerActionsResource(),
			"auth0_trigger_action":                           action.NewTriggerActionResource(),
			"auth0_attack_protection":                        attackprotection.NewResource(),
			"auth0_branding":                                 branding.NewResource(),
			"auth0_branding_theme":                           branding.NewThemeResource(),
			"auth0_branding_phone_notification_template":     branding.NewPhoneNotificationTemplateResource(),
			"auth0_client":                                   client.NewResource(),
			"auth0_client_credentials":                       client.NewCredentialsResource(),
			"auth0_client_grant":                             client.NewGrantResource(),
			"auth0_client_cimd":                              client.NewCIMDResource(),
			"auth0_client_profile":                           clientprofile.NewResource(),
			"auth0_connection":                               connection.NewResource(),
			"auth0_connection_client":                        connection.NewClientResource(),
			"auth0_connection_clients":                       connection.NewClientsResource(),
			"auth0_connection_directory":                     connection.NewDirectoryResource(),
			"auth0_connection_directory_synchronized_groups": connection.NewDirectorySynchronizedGroupsResource(),
			"auth0_connection_profile":                       connection.NewConnectionProfileResource(),
			"auth0_connection_keys":                          connection.NewKeysResource(),
			"auth0_connection_scim_configuration":            connection.NewSCIMConfigurationResource(),
			"auth0_connection_scim_token":                    connection.NewSCIMTokenResource(),
			"auth0_custom_domain":                            customdomain.NewResource(),
			"auth0_custom_domain_default":                    customdomain.NewDefaultResource(),
			"auth0_custom_domain_verification":               customdomain.NewVerificationResource(),
			"auth0_email_provider":                           email.NewResource(),
			"auth0_email_template":                           email.NewTemplateResource(),
			"auth0_event_stream":                             eventstream.NewResource(),
			"auth0_encryption_key_manager":                   encryptionkeymanager.NewEncryptionKeyManagerResource(),
			"auth0_experiment":                               experiment.NewResource(),
			"auth0_experiment_feature_flag":                  experimentfeatureflag.NewResource(),
			"auth0_experiment_segment":                       experimentsegment.NewResource(),
			"auth0_flow":                                     flow.NewResource(),
			"auth0_flow_vault_connection":                    flow.NewVaultConnectionResource(),
			"auth0_form":                                     form.NewResource(),
			"auth0_guardian":                                 guardian.NewResource(),
			"auth0_hook":                                     hook.NewResource(),
			"auth0_log_stream":                               logstream.NewResource(),
			"auth0_metric_stream":                            metricstream.NewResource(),
			"auth0_organization":                             organization.NewResource(),
			"auth0_organization_client":                      organization.NewClientResource(),
			"auth0_organization_clients":                     organization.NewClientsResource(),
			"auth0_organization_client_grant":                organization.NewOrganizationClientGrantResource(),
			"auth0_organization_connection":                  organization.NewConnectionResource(),
			"auth0_organization_connections":                 organization.NewConnectionsResource(),
			"auth0_organization_discovery_domain":            organization.NewDiscoveryDomainResource(),
			"auth0_organization_discovery_domains":           organization.NewDiscoveryDomainsResource(),
			"auth0_organization_member":                      organization.NewMemberResource(),
			"auth0_organization_member_role":                 organization.NewMemberRoleResource(),
			"auth0_organization_member_roles":                organization.NewMemberRolesResource(),
			"auth0_organization_members":                     organization.NewMembersResource(),
			"auth0_organization_template":                    organizationtemplate.NewResource(),
			"auth0_organization_template_assignment":         organizationtemplate.NewAssignmentResource(),
			"auth0_network_acl":                              networkacl.NewResource(),
			"auth0_network_acl_key":                          networkaclkey.NewResource(),
			"auth0_pages":                                    page.NewResource(),
			"auth0_phone_provider":                           branding.NewPhoneProviderResource(),
			"auth0_phone_notification_template":              branding.NewPhoneNotificationTemplateResource(),
			"auth0_portal":                                   portal.NewResource(),
			"auth0_prompt":                                   prompt.NewResource(),
			"auth0_prompt_custom_text":                       prompt.NewCustomTextResource(),
			"auth0_prompt_partials":                          prompt.NewPartialsResource(),
			"auth0_prompt_screen_partial":                    prompt.NewScreenPartialResource(),
			"auth0_prompt_screen_partials":                   prompt.NewScreenPartialsResource(),
			"auth0_prompt_screen_renderer":                   prompt.NewPromptScreenRenderResource(),
			"auth0_rate_limit_policy":                        ratelimitpolicy.NewResource(),
			"auth0_resource_server":                          resourceserver.NewResource(),
			"auth0_resource_server_scope":                    resourceserver.NewScopeResource(),
			"auth0_resource_server_scopes":                   resourceserver.NewScopesResource(),
			"auth0_risk_assessments":                         riskassessment.NewResource(),
			"auth0_risk_assessments_new_device":              riskassessment.NewDeviceSettingResource(),
			"auth0_role":                                     role.NewResource(),
			"auth0_role_permission":                          role.NewPermissionResource(),
			"auth0_role_permissions":                         role.NewPermissionsResource(),
			"auth0_rule":                                     rule.NewResource(),
			"auth0_rule_config":                              rule.NewConfigResource(),
			"auth0_self_service_profile":                     selfserviceprofile.NewResource(),
			"auth0_self_service_profile_custom_text":         selfserviceprofile.NewCustomTextResource(),
			"auth0_supplemental_signals":                     supplementalsignals.NewResource(),
			"auth0_tenant":                                   tenant.NewResource(),
			"auth0_token_exchange_profile":                   tokenexchangeprofile.NewResource(),
			"auth0_user":                                     user.NewResource(),
			"auth0_user_attribute_profile":                   userattributeprofile.NewResource(),
			"auth0_user_permission":                          user.NewPermissionResource(),
			"auth0_user_permissions":                         user.NewPermissionsResource(),
			"auth0_user_role":                                user.NewRoleResource(),
			"auth0_user_roles":                               user.NewRolesResource(),
			"auth0_workload_identity_issuer":                 workloadidentityissuer.NewResource(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"auth0_attack_protection":                        attackprotection.NewDataSource(),
			"auth0_action_module":                            action.NewModuleDataSource(),
			"auth0_action_module_versions":                   action.NewModuleVersionsDataSource(),
			"auth0_action_module_version":                    action.NewModuleVersionDataSource(),
			"auth0_action_module_actions":                    action.NewModuleActionsDataSource(),
			"auth0_action":                                   action.NewDataSource(),
			"auth0_agent":                                    agent.NewDataSource(),
			"auth0_branding":                                 branding.NewDataSource(),
			"auth0_branding_theme":                           branding.NewThemeDataSource(),
			"auth0_branding_phone_notification_template":     branding.NewPhoneNotificationTemplateDataSource(),
			"auth0_client":                                   client.NewDataSource(),
			"auth0_clients":                                  client.NewClientsDataSource(),
			"auth0_client_grants":                            client.NewClientGrantsDataSource(),
			"auth0_client_grant_organizations":               client.NewClientGrantOrganizationsDataSource(),
			"auth0_client_profile":                           clientprofile.NewDataSource(),
			"auth0_connection":                               connection.NewDataSource(),
			"auth0_connection_directory":                     connection.NewDirectoryDataSource(),
			"auth0_connection_directory_default_mapping":     connection.NewDirectoryDefaultMappingDataSource(),
			"auth0_connection_directory_synchronized_groups": connection.NewDirectorySynchronizedGroupsDataSource(),
			"auth0_connection_keys":                          connection.NewKeysDataSource(),
			"auth0_connection_profile":                       connection.NewConnectionProfileDataSource(),
			"auth0_connection_scim_configuration":            connection.NewSCIMConfigurationDataSource(),
			"auth0_custom_domain":                            customdomain.NewDataSource(),
			"auth0_custom_domains":                           customdomain.NewCustomDomainsDataSource(),
			"auth0_event_stream":                             eventstream.NewDataSource(),
			"auth0_experiment":                               experiment.NewDataSource(),
			"auth0_experiment_feature_flag":                  experimentfeatureflag.NewDataSource(),
			"auth0_experiment_segment":                       experimentsegment.NewDataSource(),
			"auth0_flow":                                     flow.NewDataSource(),
			"auth0_flow_vault_connection":                    flow.NewVaultConnectionDataSource(),
			"auth0_form":                                     form.NewDataSource(),
			"auth0_metric_stream":                            metricstream.NewDataSource(),
			"auth0_organization":                             organization.NewDataSource(),
			"auth0_organization_role_members":                organization.NewRoleMembersDataSource(),
			"auth0_organization_role_groups":                 organization.NewRoleGroupsDataSource(),
			"auth0_organization_template":                    organizationtemplate.NewDataSource(),
			"auth0_organization_template_organizations":      organizationtemplate.NewOrganizationsDataSource(),
			"auth0_organization_client":                      organization.NewClientDataSource(),
			"auth0_organization_clients":                     organization.NewClientsDataSource(),
			"auth0_organizations":                            organization.NewOrganizationsDataSource(),
			"auth0_network_acl":                              networkacl.NewDataSource(),
			"auth0_network_acl_key":                          networkaclkey.NewDataSource(),
			"auth0_outbound_ips":                             outboundips.NewDataSource(),
			"auth0_pages":                                    page.NewDataSource(),
			"auth0_phone_provider":                           branding.NewPhoneProviderDataSource(),
			"auth0_phone_notification_template":              branding.NewPhoneNotificationTemplateDataSource(),
			"auth0_portal":                                   portal.NewDataSource(),
			"auth0_prompt_screen_partials":                   prompt.NewPromptScreenPartialsDataSource(),
			"auth0_prompt_screen_renderer":                   prompt.NewPromptScreenRenderDataSource(),
			"auth0_rate_limit_policies":                      ratelimitpolicy.NewRateLimitPoliciesDataSource(),
			"auth0_rate_limit_policy":                        ratelimitpolicy.NewDataSource(),
			"auth0_resource_server":                          resourceserver.NewDataSource(),
			"auth0_role":                                     role.NewDataSource(),
			"auth0_self_service_profile":                     selfserviceprofile.NewDataSource(),
			"auth0_signing_keys":                             signingkey.NewDataSource(),
			"auth0_tenant":                                   tenant.NewDataSource(),
			"auth0_token_exchange_profile":                   tokenexchangeprofile.NewDataSource(),
			"auth0_user":                                     user.NewDataSource(),
			"auth0_user_connected_accounts":                  user.NewConnectedAccountsDataSource(),
			"auth0_user_organizations":                       user.NewOrganizationsDataSource(),
			"auth0_user_attribute_profile":                   userattributeprofile.NewDataSource(),
			"auth0_workload_identity_issuer":                 workloadidentityissuer.NewDataSource(),
		},
	}

	provider.ConfigureContextFunc = config.ConfigureProvider(&provider.TerraformVersion)

	return provider
}
