package resourceserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/auth0/go-auth0/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-multierror"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/auth0/terraform-provider-auth0/internal/config"
	internalError "github.com/auth0/terraform-provider-auth0/internal/error"
)

const (
	auth0ManagementAPIName = "Auth0 Management API"
	auth0MyAccountAPIName  = "Auth0 My Account API"

	typeNotClearedDetail = "The Auth0 API refused to clear the type because the resource server still has " +
		"`dev.ucp` scopes. Remove those scopes (for example the `auth0_resource_server_scopes` resource) first, " +
		"then apply again to clear the type. Until then, `type` remains set on the resource server."
)

// NewResource will return a new auth0_resource_server resource.
func NewResource() *schema.Resource {
	return &schema.Resource{
		CreateContext: createResourceServer,
		ReadContext:   readResourceServer,
		UpdateContext: updateResourceServer,
		DeleteContext: deleteResourceServer,
		CustomizeDiff: validateResourceServer,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Description: "With this resource, you can set up APIs that can be consumed from your authorized applications.",
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Friendly name for the resource server. Cannot include `<` or `>` characters.",
			},
			"identifier": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
				Description: "Unique identifier for the resource server. Used as the audience parameter " +
					"for authorization calls. Cannot be changed once set.",
			},
			"signing_alg": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringInSlice([]string{
					"HS256",
					"RS256",
					"PS256",
				}, true),
				Description: "Algorithm used to sign JWTs. Options include `HS256`, `RS256`, and `PS256`.",
			},
			"signing_secret": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: func(i interface{}, k string) (s []string, es []error) {
					v, ok := i.(string)
					if !ok {
						es = append(es, fmt.Errorf("expected type of %s to be string", k))
						return
					}
					minLength := 16
					if len(v) < minLength {
						es = append(es, fmt.Errorf("expected length of %s to be at least %d, %q is %d", k, minLength, v, len(v)))
					}
					return
				},
				Description: "Secret used to sign tokens when using symmetric algorithms (HS256).",
			},
			"allow_offline_access": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Indicates whether refresh tokens can be issued for this resource server.",
			},
			"allow_online_access": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Indicates whether Online Refresh Tokens can be issued for this resource server. (EA Only)",
			},
			"allow_online_access_with_ephemeral_sessions": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Indicates whether Online Refresh Tokens can be issued even when sessions are configured as ephemeral. (EA Only)",
			},
			"require_consent_non_repudiation": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				Description: "When true, the authorization server will reject consent decisions " +
					"that do not include a valid signature and kid. (EA Only)",
			},
			"token_lifetime": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				Description: "Number of seconds during which access tokens issued for this resource server " +
					"from the token endpoint remain valid.",
			},
			"token_lifetime_for_web": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				Description: "Number of seconds during which access tokens issued for this resource server via " +
					"implicit or hybrid flows remain valid. Cannot be greater than the `token_lifetime` value.",
			},
			"token_lifetime_for_anonymous_access_tokens": {
				Type:     schema.TypeInt,
				Optional: true,
				Description: "Number of seconds during which anonymous-session access tokens issued for this " +
					"resource server remain valid. Must be between 86400 (1 day) and 2592000 (30 days) when present. " +
					"Removing this attribute clears the value on the API. (EA only)",
			},
			"type": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					management.ResourceServerTypeUniversalCommerceProtocolServer,
				}, false),
				Description: "Type of the resource server. Only `universal_commerce_protocol_server` is supported, and only one typed resource server is allowed per tenant. " +
					"Removing this attribute clears the type on the API, which requires that any `dev.ucp` scopes on the " +
					"resource server are removed first. If they are still present, the apply warns and keeps the type; " +
					"apply again once the scopes are gone. (EA only).",
			},
			"access_token": {
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Description: "Configuration for the access tokens issued for this resource server. Remove the block to clear the configuration on the API. (EA only)",
				// An empty `access_token {}` block in config removes it from API.
				// Hence supress it to avoid a constant "+ access_token {}" diff.
				DiffSuppressFunc: func(k, oldValue, newValue string, data *schema.ResourceData) bool {
					// Supress only if access_token is empty but block-count is 0 in state and 1 in config.
					if k == "access_token.#" && oldValue == "0" && newValue == "1" {
						return isEmptyAccessTokenBlock(data.GetRawConfig().GetAttr("access_token"))
					}
					return false
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"claims_mapping": {
							Type:        schema.TypeList,
							Optional:    true,
							MaxItems:    1,
							Description: "Configuration for mapping claims into the access tokens issued for this resource server. (EA only)",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"custom_claims": {
										Type:        schema.TypeList,
										Optional:    true,
										MaxItems:    20,
										Description: "Custom claims to include in the access tokens issued for this resource server. Maximum of 20 claims. Setting an empty list clears the custom claims on the API. (EA only)",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"name": {
													Type:        schema.TypeString,
													Required:    true,
													Description: "Name of the claim to emit in the access token. Reserved OIDC/JWT claim names are not allowed.",
												},
												"expression": {
													Type:        schema.TypeString,
													Required:    true,
													Description: "Expression used to resolve the claim value, given as a dot-path read from the request context (for example `anonymous_session.metadata.country`).",
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"skip_consent_for_verifiable_first_party_clients": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Indicates whether to skip user consent for applications flagged as first party.",
			},
			"verification_location": {
				Type:     schema.TypeString,
				Optional: true,
				Description: "URL from which to retrieve JWKs for this resource server. " +
					"Used for verifying the JWT sent to Auth0 for token introspection.",
			},
			"enforce_policies": {
				Type:     schema.TypeBool,
				Computed: true,
				Optional: true,
				Description: "If this setting is enabled, RBAC authorization policies will be enforced for this API. " +
					"Role and permission assignments will be evaluated during the login transaction.",
			},
			"token_dialect": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringInSlice([]string{
					"access_token",
					"access_token_authz",
					"rfc9068_profile",
					"rfc9068_profile_authz",
				}, true),
				Description: "Dialect of access tokens that should be issued for this resource server. " +
					"Options include `access_token`, `rfc9068_profile`, `access_token_authz`, and `rfc9068_profile_authz`. " +
					"`access_token` is a JWT containing standard Auth0 claims. `rfc9068_profile` is a JWT conforming to the IETF JWT Access Token Profile. " +
					"`access_token_authz` is a JWT containing standard Auth0 claims, including RBAC permissions claims. `rfc9068_profile_authz` is a JWT conforming to the IETF JWT Access Token Profile, including RBAC permissions claims. " +
					"RBAC permissions claims are available if RBAC (`enforce_policies`) is enabled for this API. " +
					"For more details, refer to [Access Token Profiles](https://auth0.com/docs/secure/tokens/access-tokens/access-token-profiles).",
			},
			"consent_policy": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringInSlice([]string{
					"transactional-authorization-with-mfa",
					"null",
				}, true),
				Description: "Consent policy for this resource server. " +
					"Options include `transactional-authorization-with-mfa`, or `null` to disable.",
			},
			"authorization_details": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "Authorization details for this resource server.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Type of authorization details.",
						},
						"disable": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Disable authorization details.",
						},
					},
				},
			},
			"token_encryption": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Description: "Configuration for JSON Web Encryption(JWE) of tokens for this resource server.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"format": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ValidateFunc: validation.StringInSlice([]string{
								"compact-nested-jwe",
							}, true),
							RequiredWith: []string{"token_encryption.0.encryption_key"},
							Description: "Format of the token encryption. " +
								"Only `compact-nested-jwe` is supported.",
						},
						"encryption_key": {
							Type:         schema.TypeList,
							Optional:     true,
							Computed:     true,
							MaxItems:     1,
							RequiredWith: []string{"token_encryption.0.format"},
							Description:  "Authorization details for this resource server.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"name": {
										Type:        schema.TypeString,
										Optional:    true,
										Computed:    true,
										Description: "Name of the encryption key.",
									},
									"algorithm": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "Algorithm used to encrypt the token.",
									},
									"kid": {
										Type:        schema.TypeString,
										Optional:    true,
										Computed:    true,
										Description: "Key ID.",
									},
									"pem": {
										Type:        schema.TypeString,
										Required:    true,
										Description: "PEM-formatted public key. Must be JSON escaped.",
									},
								},
							},
						},
						"disable": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Disable token encryption.",
						},
					},
				},
			},
			"proof_of_possession": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Description: "Configuration settings for proof-of-possession for this resource server.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"mechanism": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ValidateFunc: validation.StringInSlice([]string{
								"mtls", "dpop",
							}, true),
							Description: "Mechanism used for proof-of-possession. " +
								"`mtls` or `dpop` is supported.",
						},
						"required": {
							Type:        schema.TypeBool,
							Optional:    true,
							Computed:    true,
							Description: "Indicates whether proof-of-possession is required with this resource server.",
						},
						"disable": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Disable proof-of-possession.",
						},
						"required_for": {
							Type:     schema.TypeString,
							Optional: true,
							ValidateFunc: validation.StringInSlice([]string{
								"all_clients", "public_clients",
							}, true),
							Description: "Specifies which client types require Proof-of-Possession" +
								"`all_clients` or `public_clients` is supported.",
						},
					},
				},
			},
			"authorization_policy": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Description: "Authorization policy for the resource server. Omit the block to keep the current policy. " +
					"Declare an empty `authorization_policy {}` block to remove the policy on the API. (EA Only)",
				DiffSuppressFunc: suppressEmptyAuthorizationPolicyBlockDiff,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Not Computed, so that an empty block plans the removal.
						"policy_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Identifier of the authorization policy.",
						},
					},
				},
			},
			"subject_type_authorization": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Description: "Authorization policies for user and client flows.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "User authorization policies for the resource server.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"policy": {
										Type:     schema.TypeString,
										Optional: true,
										ValidateFunc: validation.StringInSlice([]string{
											"allow_all",
											"deny_all",
											"require_client_grant",
										}, false),
										Description: "User flows policy. One of `allow_all`, `deny_all`, `require_client_grant`.",
									},
								},
							},
						},
						"client": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "Client authorization policies for the resource server.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"policy": {
										Type:     schema.TypeString,
										Optional: true,
										ValidateFunc: validation.StringInSlice([]string{
											"deny_all",
											"require_client_grant",
										}, false),
										Description: "Client flows policy. One of `deny_all`, `require_client_grant`.",
									},
								},
							},
						},
						"anonymous_user": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "Anonymous user authorization policies for the resource server. (EA only)",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"policy": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"deny_all",
											"require_client_grant",
										}, false),
										Description: "Anonymous user flows policy. One of `deny_all`, `require_client_grant`. Defaults to `deny_all` (EA only)",
									},
								},
							},
						},
					},
				},
			},
			"client_id": {
				Type:     schema.TypeString,
				Computed: true,
				Description: "The ID of the client associated with this resource server. If a client has been created " +
					"and linked to this resource server, this field will be populated with that client's ID.",
			},
			"is_system": {
				Type:        schema.TypeBool,
				Computed:    true,
				Description: "Indicates whether this resource server is a special resource server created by Auth0. It cannot be modified or deleted directly.",
			},
		},
	}
}

// suppressEmptyAuthorizationPolicyBlockDiff hides the constant "+ authorization_policy {}" diff of an empty block.
func suppressEmptyAuthorizationPolicyBlockDiff(k, oldValue, newValue string, data *schema.ResourceData) bool {
	if k != "authorization_policy.#" || oldValue != "0" || newValue != "1" {
		return false
	}

	return isEmptyAuthorizationPolicyBlock(data.GetRawConfig().GetAttr("authorization_policy"))
}

func createResourceServer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPI()

	resourceServer := expandResourceServer(data)

	if err := api.ResourceServer.Create(ctx, resourceServer); err != nil {
		return diag.FromErr(err)
	}

	data.SetId(resourceServer.GetID())

	// The create request cannot carry null, so an empty block clears the policy in a follow-up PATCH.
	if resourceServer.AuthorizationPolicy != nil &&
		isEmptyAuthorizationPolicyBlock(data.GetRawConfig().GetAttr("authorization_policy")) {
		nullPolicy := map[string]interface{}{"authorization_policy": nil}
		if err := api.Request(ctx, http.MethodPatch, api.URI("resource-servers", data.Id()), nullPolicy); err != nil {
			return diag.FromErr(err)
		}
	}

	return readResourceServer(ctx, data, meta)
}

func updateResourceServer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPI()

	resourceServer := expandResourceServer(data)

	if err := api.ResourceServer.Update(ctx, data.Id(), resourceServer); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	var warnings diag.Diagnostics

	nullFields := fetchNullableFields(data)

	// Clearing the type is sent on its own so a rejection of it cannot mask the
	// outcome of the other nullable fields.
	_, clearingType := nullFields["type"]
	delete(nullFields, "type")

	if len(nullFields) != 0 {
		if err := api.Request(ctx, http.MethodPatch, api.URI("resource-servers", data.Id()), nullFields); err != nil {
			return diag.FromErr(err)
		}
	}

	if clearingType {
		typeField := map[string]interface{}{"type": nil}
		if err := api.Request(ctx, http.MethodPatch, api.URI("resource-servers", data.Id()), typeField); err != nil {
			if !IsUCPScopesReservedError(err) {
				return diag.FromErr(err)
			}

			tflog.Debug(ctx, "Clearing the resource server type was rejected by the API.", map[string]interface{}{
				"error": err.Error(),
			})
			warnings = append(warnings, diag.Diagnostic{
				Severity:      diag.Warning,
				Summary:       "Resource server type was not cleared",
				Detail:        typeNotClearedDetail,
				AttributePath: cty.GetAttrPath("type"),
			})
		}
	}
	time.Sleep(200 * time.Millisecond)

	return append(warnings, readResourceServer(ctx, data, meta)...)
}

// IsUCPScopesReservedError reports whether the error is the 400 returned when
// clearing the type of a resource server that still has `dev.ucp` scopes.
func IsUCPScopesReservedError(err error) bool {
	var mErr management.Error
	if !errors.As(err, &mErr) || mErr.Status() != http.StatusBadRequest {
		return false
	}

	return strings.Contains(mErr.Error(), "dev.ucp") && strings.Contains(mErr.Error(), "reserved")
}

func validateResourceServer(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	var result *multierror.Error

	// The "Auth0 My Account API" resource server has a fixed name on the Auth0
	// side and cannot be renamed. Suppress any planned change to "name" so we
	// don't produce a perpetual diff when users define a different name in
	// their configuration.
	if resourceServerIsAuth0MyAccountAPI(diff.GetRawState()) && diff.HasChange("name") {
		if err := diff.Clear("name"); err != nil {
			return err
		}
	}

	authorizationDetailsConfig := diff.GetRawConfig().GetAttr("authorization_details")
	if !authorizationDetailsConfig.IsNull() {
		disable := false
		found := false

		authorizationDetailsConfig.ForEachElement(func(_ cty.Value, cfg cty.Value) (stop bool) {
			if !cfg.GetAttr("disable").IsNull() && cfg.GetAttr("disable").True() {
				disable = true
			}
			if !cfg.GetAttr("type").IsNull() {
				found = true
			}
			return stop
		})
		if disable && found {
			result = multierror.Append(
				result,
				fmt.Errorf("only one of disable and type should be set in the authorization_details block"),
			)
		}
	}

	tokenEncryptionConfig := diff.GetRawConfig().GetAttr("token_encryption")
	if !tokenEncryptionConfig.IsNull() {
		disable := false
		found := false

		tokenEncryptionConfig.ForEachElement(func(_ cty.Value, cfg cty.Value) (stop bool) {
			if !cfg.GetAttr("disable").IsNull() && cfg.GetAttr("disable").True() {
				disable = true
			}
			if !cfg.GetAttr("format").IsNull() {
				found = true
			}
			if !cfg.GetAttr("encryption_key").IsNull() && cfg.GetAttr("encryption_key").LengthInt() > 0 {
				found = true
			}
			return stop
		})
		if disable && found {
			result = multierror.Append(
				result,
				fmt.Errorf("only one of disable and format or encryption_key should be set in the token_encryption blocks"),
			)
		}
	}

	proofOfPossessionConfig := diff.GetRawConfig().GetAttr("proof_of_possession")
	if !proofOfPossessionConfig.IsNull() {
		disable := false
		found := false

		proofOfPossessionConfig.ForEachElement(func(_ cty.Value, cfg cty.Value) (stop bool) {
			if !cfg.GetAttr("disable").IsNull() && cfg.GetAttr("disable").True() {
				disable = true
			}
			if !cfg.GetAttr("mechanism").IsNull() {
				found = true
			}
			if !cfg.GetAttr("required").IsNull() && cfg.GetAttr("required").True() {
				found = true
			}
			return stop
		})
		if disable && found {
			result = multierror.Append(
				result,
				fmt.Errorf("only one of disable and mechanism or required should be set in the proof_of_possession block"),
			)
		}
	}

	return result.ErrorOrNil()
}

func readResourceServer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	api := meta.(*config.Config).GetAPI()

	resourceServer, err := api.ResourceServer.Read(ctx, data.Id())
	if err != nil {
		return internalError.HandleReadAPIError("auth0_resource_server", data, err)
	}

	// Ensuring the ID is the resource server ID and not the identifier,
	// as both can be used to find a resource server with the Read() func.
	data.SetId(resourceServer.GetID())

	return diag.FromErr(flattenResourceServer(data, resourceServer))
}

func deleteResourceServer(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	if resourceServerIsAuth0ManagementAPI(data.GetRawState()) {
		return nil
	}

	api := meta.(*config.Config).GetAPI()

	if err := api.ResourceServer.Delete(ctx, data.Id()); err != nil {
		return diag.FromErr(internalError.HandleAPIError(data, err))
	}

	return nil
}
