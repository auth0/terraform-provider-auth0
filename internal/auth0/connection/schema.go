package connection

import (
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

var allowedDPoPSigningAlgorithms = []string{"ES256", "ES384", "ES512", "Ed25519"}

var resourceSchema = map[string]*schema.Schema{
	"name": {
		Type:     schema.TypeString,
		Required: true,
		ForceNew: true,
		Description: "Name of the connection. This value is immutable and changing it " +
			"requires the creation of a new resource.",
	},
	"display_name": {
		Type:        schema.TypeString,
		Optional:    true,
		Computed:    true,
		Description: "Name used in login screen.",
	},
	"is_domain_connection": {
		Type:        schema.TypeBool,
		Optional:    true,
		Computed:    true,
		Description: "Indicates whether the connection is domain level.",
	},
	"strategy": {
		Type:     schema.TypeString,
		Required: true,
		ValidateFunc: validation.StringInSlice([]string{
			"ad", "adfs", "amazon", "apple", "dropbox", "bitbucket", "aol",
			"auth0-adldap", "auth0-oidc", "auth0", "baidu", "bitly",
			"box", "custom", "daccount", "dwolla", "email",
			"evernote-sandbox", "evernote", "exact", "facebook",
			"fitbit", "flickr", "github", "google-apps",
			"google-oauth2", "guardian", "instagram", "ip", "linkedin",
			"miicard", "oauth1", "oauth2", "office365", "oidc", "okta", "paypal",
			"paypal-sandbox", "pingfederate", "planningcenter",
			"renren", "salesforce-community", "salesforce-sandbox",
			"salesforce", "samlp", "sharepoint", "shopify", "sms",
			"soundcloud", "thecity-sandbox", "thecity",
			"thirtysevensignals", "twitter", "untappd", "vkontakte",
			"waad", "weibo", "windowslive", "wordpress", "yahoo",
			"yammer", "yandex", "line",
		}, true),
		ForceNew:    true,
		Description: "Type of the connection, which indicates the identity provider.",
	},
	"metadata": {
		Type: schema.TypeMap,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
		Optional:         true,
		ValidateDiagFunc: validation.MapValueLenBetween(0, 255),
		Description: "Metadata associated with the connection, in the form of a map of string values " +
			"(max 255 chars).",
	},
	"realms": {
		Type: schema.TypeList,
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
		Optional: true,
		Computed: true,
		Description: "Defines the realms for which the connection will be used (e.g., email domains). " +
			"If not specified, the connection name is added as the realm.",
	},
	"show_as_button": {
		Type:        schema.TypeBool,
		Optional:    true,
		Description: "Display connection as a button. Only available on enterprise connections.",
	},
	// The options_client_secret_wo attribute is a sibling of the Computed options block because
	// the SDK does not allow WriteOnly attributes inside a Computed block.
	"options_client_secret_wo": {
		Type:          schema.TypeString,
		Optional:      true,
		WriteOnly:     true,
		Sensitive:     true,
		ConflictsWith: []string{"options.0.client_secret"},
		RequiredWith:  []string{"options_client_secret_wo_version"},
		Description: "The strategy's client secret (write-only). This value is **not** stored in " +
			"Terraform state and can be sourced from an ephemeral value. Bump " +
			"`options_client_secret_wo_version` to rotate it. Conflicts with `options.client_secret`.",
	},
	"options_client_secret_wo_version": {
		Type:         schema.TypeInt,
		Optional:     true,
		RequiredWith: []string{"options_client_secret_wo"},
		Description: "Version counter for `options_client_secret_wo`, required whenever the write-only secret is set. " +
			"Must be a positive integer starting at `1`. This value signals rotation intent, " +
			"though the secret is resent even for other config updates.",
	},
	"options":                         optionsSchema,
	"authentication":                  authenticationSchema,
	"connected_accounts":              connectedAccountsSchema,
	"cross_app_access_requesting_app": crossAppAccessRequestingAppSchema,
	"cross_app_access_resource_app":   crossAppAccessResourceAppSchema,
}

var optionsSchema = &schema.Schema{
	Type:        schema.TypeList,
	Computed:    true,
	Optional:    true,
	MaxItems:    1,
	Description: "Configuration settings for connection options.",
	Elem: &schema.Resource{
		Schema: map[string]*schema.Schema{
			"custom_password_hash": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Description: "Configure custom password hashing within a connection. (EA only)",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"action_id": {
							Required: true,
							Type:     schema.TypeString,
							Description: "Id of an existing action that should be invoked when validating a universal password hash. " +
								"This action must support password-hash-migration trigger",
						},
					},
				},
			},
			"validation": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Description: "Validation of the minimum and maximum values allowed for a user to have as username.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"username": {
							Optional:    true,
							Type:        schema.TypeList,
							MaxItems:    1,
							Description: "Specifies the `min` and `max` values of username length.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"min": {
										Type:         schema.TypeInt,
										Optional:     true,
										ValidateFunc: validation.IntAtLeast(1),
									},
									"max": {
										Type:         schema.TypeInt,
										Optional:     true,
										ValidateFunc: validation.IntAtLeast(1),
									},
								},
							},
						},
					},
				},
				Optional: true,
			},
			"password_policy": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringInSlice([]string{
					"none", "low", "fair", "good", "excellent",
				}, false),
				DiffSuppressFunc: suppressPasswordPolicyNoneDiff,
				Description: "Indicates level of password strength to enforce during authentication. " +
					"A strong password policy will make it difficult, if not improbable, for someone " +
					"to guess a password through either manual or automated means. " +
					"Options include `none`, `low`, `fair`, `good`, `excellent`.",
			},
			"password_history": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"size": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
				Description: "Configuration settings for the password history " +
					"that is maintained for each user to prevent the reuse of passwords.",
			},
			"password_no_personal_info": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
				Description: "Configuration settings for the password personal info check, " +
					"which does not allow passwords that contain any part " +
					"of the user's personal data, including user's `name`, `username`, `nickname`, " +
					"`user_metadata.name`, `user_metadata.first`, `user_metadata.last`, user's `email`, " +
					"or first part of the user's `email`.",
			},
			"password_dictionary": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable": {
							Type:     schema.TypeBool,
							Optional: true,
							Description: "Indicates whether the password dictionary check " +
								"is enabled for this connection.",
						},
						"dictionary": {
							Type:     schema.TypeSet,
							Elem:     &schema.Schema{Type: schema.TypeString},
							Optional: true,
							Description: "Customized contents of the password dictionary. By default, " +
								"the password dictionary contains a list of the " +
								"[10,000 most common passwords](https://github.com/danielmiessler/SecLists/blob/master/Passwords/Common-Credentials/10k-most-common.txt); " +
								"your customized content is used in addition to the default password dictionary. " +
								"Matching is not case-sensitive.",
						},
					},
				},
				Description: "Configuration settings for the password dictionary check, " +
					"which does not allow passwords that are part of the password dictionary.",
			},
			"password_complexity_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"min_length": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntAtLeast(1),
							Description:  "Minimum number of characters allowed in passwords.",
						},
					},
				},
				Description: "Configuration settings for password complexity.",
			},
			"enable_script_context": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Set to `true` to inject context into custom DB scripts " +
					"(warning: cannot be disabled once enabled).",
			},
			"enabled_database_customization": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Set to `true` to use a legacy user store.",
			},
			"brute_force_protection": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				Description: "Indicates whether to enable brute force protection, which will limit " +
					"the number of signups and failed logins from a suspicious IP address.",
			},
			"import_mode": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Indicates whether you have a legacy user store and want to gradually migrate " +
					"those users to the Auth0 user store.",
			},
			"disable_signup": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Indicates whether to allow user sign-ups to your application.",
			},
			"disable_self_service_change_password": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Indicates whether to remove the forgot password link within the New Universal Login.",
			},
			"requires_username": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Indicates whether the user is required to provide a username " +
					"in addition to an email address.",
			},
			"custom_scripts": {
				Type:        schema.TypeMap,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
				Description: "A map of scripts used to integrate with a custom database.",
			},
			"authentication_methods": {
				Description: "Specifies the authentication methods and their configuration (enabled or disabled)",
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"passkey": {
							Description: "Configures passkey authentication",
							Type:        schema.TypeList,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"enabled": {
										Description: "Enables passkey authentication",
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
									},
									"signup_behavior": {
										Description: "Specifies whether passkey is allowed or blocked during signup flows. " +
											"Possible values: \"allow\", \"block\". This is an Early Access feature and " +
											"must be enabled for your tenant before it can be set.",
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ValidateFunc: validation.StringInSlice([]string{"allow", "block"}, false),
									},
								},
							},
							Optional: true,
							Computed: true,
							MaxItems: 1,
						},
						"password": {
							Description: "Configures password authentication",
							Type:        schema.TypeList,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"enabled": {
										Description: "Enables password authentication",
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
									},
									"api_behavior": {
										Description:  "Specifies whether password is required or optional when creating users via API. Possible values: \"required\", \"optional\". Defaults to \"required\".",
										Type:         schema.TypeString,
										Optional:     true,
										Default:      "required",
										ValidateFunc: validation.StringInSlice([]string{"required", "optional"}, false),
									},
									"signup_behavior": {
										Description:  "Specifies whether password is allowed or blocked during signup flows. Possible values: \"allow\", \"block\". Defaults to \"allow\".",
										Type:         schema.TypeString,
										Optional:     true,
										Default:      "allow",
										ValidateFunc: validation.StringInSlice([]string{"allow", "block"}, false),
									},
								},
							},
							Optional: true,
							Computed: true,
							MaxItems: 1,
						},
						"email_otp": {
							Description: "Configures Email OTP authentication",
							Type:        schema.TypeList,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"enabled": {
										Description: "Enables Email OTP authentication",
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
									},
								},
							},
							Optional: true,
							Computed: true,
							MaxItems: 1,
						},
						"phone_otp": {
							Description: "Configures Phone OTP authentication",
							Type:        schema.TypeList,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"enabled": {
										Description: "Enables Phone OTP authentication",
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
									},
								},
							},
							Optional: true,
							Computed: true,
							MaxItems: 1,
						},
					},
				},
			},
			"passkey_options": {
				Description: "Defines options for the passkey authentication method",
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"challenge_ui": {
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
							Description: "Controls the UI used to challenge the user for their passkey",
							ValidateFunc: validation.StringInSlice([]string{
								"both",
								"autofill",
								"button",
							}, false),
						},
						"local_enrollment_enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Computed:    true,
							Description: "Enables or disables enrollment prompt for local passkey when user authenticates using a cross-device passkey for the connection",
						},
						"progressive_enrollment_enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Computed:    true,
							Description: "Enables or disables progressive enrollment of passkeys for the connection",
						},
					},
				},
			},
			"scripts": {
				Type:        schema.TypeMap,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
				Description: "A map of scripts used for an OAuth connection. Only accepts a `fetchUserProfile` script.",
			},
			"configuration": {
				Type:      schema.TypeMap,
				Elem:      schema.TypeString,
				Sensitive: true,
				Optional:  true,
				Description: "A case-sensitive map of key value pairs used as configuration variables " +
					"for the `custom_script`.",
			},
			"client_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The strategy's client ID.",
			},
			"client_secret": {
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				ConflictsWith: []string{"options_client_secret_wo"},
				Description: "The strategy's client secret. " +
					"**Note:** For better security, consider using `options_client_secret_wo` instead " +
					"to avoid storing the secret in Terraform state.",
			},
			"custom_headers": {
				Type: schema.TypeSet,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"header": {
							Type:     schema.TypeString,
							Required: true,
						},
						"value": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
				Optional:    true,
				Description: "Configure extra headers to the Token endpoint of an OAuth 2.0 provider",
			},
			"allowed_audiences": {
				Type:        schema.TypeSet,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
				Description: "List of allowed audiences.",
			},
			"api_enable_users": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Enable API Access to users.",
			},
			"api_enable_groups": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Enable API Access to groups.",
			},
			"app_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "App ID.",
			},
			"domain": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Domain name.",
			},
			"domain_aliases": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Optional: true,
				Description: "List of the domains that can be authenticated using the identity provider. " +
					"Only needed for Identifier First authentication flows.",
			},
			"max_groups_to_retrieve": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Maximum number of groups to retrieve.",
			},
			"tenant_domain": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Tenant domain name.",
			},
			"use_wsfed": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Whether to use WS-Fed.",
			},
			"waad_protocol": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Protocol to use.",
			},
			"waad_common_endpoint": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Indicates whether to use the common endpoint rather than the default endpoint. " +
					"Typically enabled if you're using this for a multi-tenant application in Azure AD.",
			},
			"icon_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Icon URL.",
			},
			"ping_federate_base_url": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.IsURLWithHTTPorHTTPS,
				Description:  "Ping Federate Server URL.",
			},
			"identity_api": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"microsoft-identity-platform-v2.0",
					"azure-active-directory-v1.0",
				}, false),
				Description: "Azure AD Identity API. Available options are: " +
					"`microsoft-identity-platform-v2.0` or `azure-active-directory-v1.0`.",
			},
			"ips": {
				Type:        schema.TypeSet,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
				Computed:    true,
				Description: "A list of IPs.",
			},
			"use_cert_auth": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Indicates whether to use cert auth or not.",
			},
			"use_kerberos": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Indicates whether to use Kerberos or not.",
			},
			"disable_cache": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Indicates whether to disable the cache or not.",
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Description: "The public name of the email or SMS Connection. " +
					"In most cases this is the same name as the connection name.",
			},
			"twilio_sid": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "SID for your Twilio account.",
			},
			"twilio_token": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("TWILIO_TOKEN", nil),
				Description: "AuthToken for your Twilio account.",
			},
			"from": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Address to use as the sender.",
			},
			"syntax": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Syntax of the template body.",
			},
			"subject": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Subject line of the email.",
			},
			"template": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Body of the template.",
			},
			"totp": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"time_step": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Seconds between allowed generation of new passwords.",
						},
						"length": {
							Type:        schema.TypeInt,
							Optional:    true,
							Description: "Length of the one-time password.",
						},
					},
				},
				Description: "Configuration options for one-time passwords.",
			},
			"messaging_service_sid": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "SID for Copilot. Used when SMS Source is Copilot.",
			},
			"mfa": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Computed:    true,
				Optional:    true,
				Description: "Configuration options for multifactor authentication.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"active": {
							Type:     schema.TypeBool,
							Optional: true,
							Description: "Indicates whether multifactor authentication " +
								"is enabled for this connection.",
						},
						"return_enroll_settings": {
							Type:     schema.TypeBool,
							Optional: true,
							Description: "Indicates whether multifactor authentication " +
								"enrollment settings will be returned.",
						},
					},
				},
			},
			"otp_settings": {
				Type:     schema.TypeList,
				MaxItems: 1,
				Optional: true,
				Description: "One-time password settings for database (`auth0` strategy) connections, " +
					"configurable per delivery channel. (EA only)",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"email": otpChannelSettingsSchema("email"),
						"phone": otpChannelSettingsSchema("phone"),
					},
				},
			},
			"provider": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Defines the custom `sms_gateway` provider.",
				ValidateFunc: validation.StringInSlice([]string{
					"sms_gateway",
				}, false),
			},
			"gateway_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Defines a custom sms gateway to use instead of Twilio.",
			},
			"gateway_authentication": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Description: "Defines the parameters used to generate the auth token for the custom gateway.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"method": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Authentication method (default is `bearer` token).",
						},
						"subject": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Subject claim for the HS256 token sent to `gateway_url`.",
						},
						"audience": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Audience claim for the HS256 token sent to `gateway_url`.",
						},
						"secret": {
							Type:        schema.TypeString,
							Optional:    true,
							Sensitive:   true,
							Description: "Secret used to sign the HS256 token sent to `gateway_url`.",
						},
						"secret_base64_encoded": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Specifies whether or not the secret is Base64-encoded.",
						},
					},
				},
			},
			"forward_request_info": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Specifies whether or not request info should be forwarded to sms gateway.",
			},
			"set_user_root_attributes": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"on_each_login", "on_first_login", "never_on_login"}, false),
				Description: "Determines whether to sync user profile attributes (`name`, `given_name`, " +
					"`family_name`, `nickname`, `picture`) at each login or only on the first login. Options " +
					"include: `on_each_login`, `on_first_login`, `never_on_login`. Default value: `on_each_login`.",
			},
			"non_persistent_attrs": {
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Optional: true,
				Computed: true,
				Description: "If there are user fields that should not be stored in Auth0 databases due to " +
					"privacy reasons, you can add them to the DenyList here.",
			},
			"should_trust_email_verified_connection": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"never_set_emails_as_verified", "always_set_emails_as_verified",
				}, false),
				Description: "Choose how Auth0 sets the email_verified field in the user profile.",
			},
			"team_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Apple Team ID.",
			},
			"key_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Apple Key ID.",
			},
			"adfs_server": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "ADFS URL where to fetch the metadata source.",
			},
			"fed_metadata_xml": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Federation Metadata for the ADFS connection.",
			},
			"community_base_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Salesforce community base URL.",
			},
			"strategy_version": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "Version 1 is deprecated, use version 2.",
			},
			"scopes": {
				Type:     schema.TypeSet,
				Computed: true,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Description: "Permissions to grant to the connection. Within the Auth0 dashboard these appear " +
					"under the \"Attributes\" and \"Extended Attributes\" sections. Some examples: " +
					"`basic_profile`, `ext_profile`, `ext_nested_groups`, etc. " +
					"For strategy=google-oauth2, set custom scope URLs in `freeform_scopes` instead.",
			},
			"freeform_scopes": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Description: "Custom OAuth 2.0 scopes to request from Google, in addition to the permissions " +
					"in `scopes`. Only applicable when strategy=google-oauth2. Set to an empty list to remove all of them.",
			},
			"use_oauth_spec_scope": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Enabling this when using the connection_scope parameter, uses space as a delimiter for scopes when calling the IdP's API.",
			},
			"email": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Indicates whether to request the email scope. Used by some OAuth2 connections (e.g., LINE).",
			},
			"type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				Description: "The connection's communication channel type. For OIDC connections, accepted values are " +
					"`back_channel` and `front_channel`; for Okta Workforce connections, " +
					"only `back_channel` is accepted. " +
					"Front Channel uses the OIDC protocol with `response_mode=form_post` and `response_type=id_token`. " +
					"Back Channel uses `response_type=code`.",
			},
			"send_back_channel_nonce": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "When true and `type` is 'back_channel', includes a cryptographic nonce in authorization requests to prevent replay attacks. " +
					"The identity provider must include this nonce in the ID token for validation.",
			},
			"issuer": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Issuer URL, e.g. `https://auth.example.com`.",
			},
			"jwks_uri": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "JWKS URI.",
			},
			"discovery_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "OpenID discovery URL, e.g. `https://auth.example.com/.well-known/openid-configuration`. Also applicable to `samlp` connections (EA only).",
			},
			"token_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Token endpoint.",
			},
			"userinfo_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "User info endpoint.",
			},
			"authorization_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Authorization endpoint.",
			},
			"debug": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "When enabled, additional debug information will be generated.",
			},
			"signing_cert": {
				Type:     schema.TypeString,
				Optional: true,
				Description: "X.509 signing certificate (encoded in PEM or CER) you retrieved " +
					"from the IdP, Base64-encoded.",
				Computed: true,
			},
			"signing_key": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Description: "The key used to sign requests in the connection. Uses the `key` and `cert` " +
					"properties to provide the private key and certificate respectively.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key": {
							Type:      schema.TypeString,
							Sensitive: true,
							Required:  true,
						},
						"cert": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"decryption_key": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Description: "The key used to decrypt encrypted responses from the connection. " +
					"Uses the `key` and `cert` properties to provide the private key and certificate respectively.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"key": {
							Type:      schema.TypeString,
							Sensitive: true,
							Required:  true,
						},
						"cert": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"assertion_decryption_settings": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Description: "Settings for SAML assertion decryption. " +
					"Only applicable when strategy=samlp or pingfederate.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"algorithm_profile": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validation.StringInSlice([]string{
								"v2026-1",
							}, false),
							Description: "The algorithm profile to use for decrypting SAML assertions. " +
								"Options include: `v2026-1`.",
						},
						"algorithm_exceptions": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 10,
							Elem: &schema.Schema{
								Type:         schema.TypeString,
								ValidateFunc: validation.StringLenBetween(1, 100),
							},
							Description: "A list of insecure algorithms to allow for SAML assertion decryption.",
						},
					},
				},
			},
			"protocol_binding": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The SAML Response Binding: how the SAML token is received by Auth0 from the IdP.",
				ValidateFunc: validation.StringInSlice([]string{
					"urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect",
					"urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST",
				}, true),
			},
			"request_template": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Template that formats the SAML request.",
			},
			"user_id_attribute": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Attribute in the token that will be mapped to the user_id property in Auth0.",
			},
			"idp_initiated": {
				Type:     schema.TypeList,
				MaxItems: 1,
				Optional: true,
				Description: "Configuration options for IDP Initiated Authentication. This is an object " +
					"with the properties: `client_id`, `client_protocol`, and `client_authorize_query`.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"client_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"client_protocol": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"client_authorize_query": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"sign_in_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "SAML single login URL for the connection.",
			},
			"sign_out_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "SAML single logout URL for the connection.",
			},
			"disable_sign_out": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "When enabled, will disable sign out.",
			},
			"metadata_xml": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The XML content for the SAML metadata document. Values within the xml will take precedence over other attributes set on the options block.",
				ConflictsWith: []string{"options.0.metadata_url"},
			},
			"metadata_url": {
				Type:          schema.TypeString,
				Optional:      true,
				Description:   "The URL of the SAML metadata document.",
				ConflictsWith: []string{"options.0.metadata_xml"},
			},
			"fields_map": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsJSON,
				Description: "If you're configuring a SAML enterprise connection for a non-standard " +
					"PingFederate Server, you must update the attribute mappings.",
			},
			"sign_saml_request": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "When enabled, the SAML authentication request will be signed.",
			},
			"signature_algorithm": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Sign Request Algorithm.",
			},
			"digest_algorithm": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Sign Request Algorithm Digest.",
			},
			"entity_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Custom Entity ID for the connection.",
			},
			"pkce_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Enables Proof Key for Code Exchange (PKCE) functionality for OAuth2 connections.",
			},
			"upstream_params": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsJSON,
				Description: "You can pass provider-specific parameters to an identity provider during " +
					"authentication. The values can either be static per connection or dynamic per user.",
			},
			"oidc_metadata": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validation.StringIsJSON,
				DiffSuppressFunc: suppressOIDCMetadataDiff,
				Description: "Additional OIDC metadata to include in the discovery document. " +
					"Only applicable when strategy=oidc, okta, or samlp. On oidc and okta, Auth0 " +
					"defaults any omitted `" + strings.Join(oidcMetadataServerDefaults, "`, `") +
					"` field to false. Those defaults are not tracked in provider until set to true explisitly. (EA only)",
			},
			"global_token_revocation_jwt_iss": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Specifies the issuer of the JWT used for global token revocation for the SAML connection.",
			},
			"global_token_revocation_jwt_sub": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Specifies the subject of the JWT used for global token revocation for the SAML connection.",
			},
			"destination_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The destination URL for the SAML assertion. Used when configuring a SAML connection for proxy gateways.",
			},
			"recipient_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The recipient URL for the SAML assertion. Used when configuring a SAML connection for proxy gateways.",
			},
			"auth_params": {
				Type: schema.TypeMap,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Optional: true,
				Description: "Query string parameters to be included as part " +
					"of the generated passwordless email link.",
			},
			"connection_settings": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Description: "Proof Key for Code Exchange (PKCE) configuration settings for an OIDC or Okta Workforce connection.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"pkce": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"auto", "S256", "plain", "disabled"}, false),
							Description: "PKCE configuration. Possible values: `auto` (uses the strongest algorithm available), " +
								"`S256` (uses the SHA-256 algorithm), `plain` (uses plaintext as described in the PKCE specification) " +
								"or `disabled` (disables support for PKCE).",
						},
					},
				},
			},
			"federated_connections_access_tokens": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Description: "Configuration for collecting access tokens and refresh tokens from federated connections. Only applicable for OIDC connections.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"active": {
							Type:        schema.TypeBool,
							Optional:    true,
							Computed:    true,
							Description: "When enabled, Auth0 will collect and store access tokens and refresh tokens obtained from federated connections during authentication.",
						},
					},
				},
			},
			"attribute_map": {
				Type:     schema.TypeList,
				MaxItems: 1,
				Computed: true,
				Optional: true,
				Description: "OpenID Connect and Okta Workforce connections can automatically map claims received " +
					"from the identity provider (IdP). Only applicable when strategy=oidc or okta. " +
					"You can configure this mapping through a library template " +
					"provided by Auth0 or by entering your own template directly. Click [here](https://auth0.com/docs/authenticate/identity-providers/enterprise-identity-providers/configure-pkce-claim-mapping-for-oidc#map-claims-for-oidc-connections) for more info.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"mapping_mode": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"use_map", "bind_all", "basic_profile"}, false),
							Description:  "Method used to map incoming claims. Possible values: `use_map` (Okta or OIDC), `bind_all` (OIDC) or `basic_profile` (Okta).",
						},
						"userinfo_scope": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "This property defines the scopes that Auth0 sends to the IdP’s UserInfo endpoint when requested.",
						},
						"attributes": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringIsJSON,
							Description: "This property is an object containing mapping information that allows Auth0 " +
								"to interpret incoming claims from the IdP. Mapping information must be provided as " +
								"key/value pairs. ",
						},
					},
				},
			},
			"map_user_id_to_id": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				Description: "By default Auth0 maps `user_id` to `email`. Enabling this setting changes the behavior " +
					"to map `user_id` to 'id' instead. This can only be defined on a new Google Workspace connection " +
					"and can not be changed once set.",
			},
			"precedence": {
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{
						"email",
						"phone_number",
						"username",
					}, true),
				},
				MaxItems: 3,
				Optional: true,
				Computed: false,
				Description: "Order of attributes for precedence in identification." +
					"Valid values: email, phone_number, username. " +
					"If Precedence is set, it must contain all values (email, phone_number, username) in specific order",
			},
			"attributes": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: false,
				Description: "Order of attributes for precedence in identification." +
					"Valid values: email, phone_number, username. " +
					"If Precedence is set, it must contain all values (email, phone_number, username) in specific order",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"email": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    false,
							Description: "Connection Options for Email Attribute",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"identifier": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Connection Options Email Attribute Identifier",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"active": {
													Type:        schema.TypeBool,
													Optional:    true,
													Computed:    true,
													Description: "Defines whether email attribute is active as an identifier",
												},
												"default_method": {
													Type:        schema.TypeString,
													Optional:    true,
													Computed:    false,
													Description: "Gets and Sets the default authentication method for the email identifier type. Valid values: `password`, `email_otp`",
													ValidateFunc: validation.StringInSlice([]string{
														"password",
														"email_otp",
													}, false),
												},
											},
										},
									},
									"profile_required": {
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
										Description: "Defines whether Profile is required",
									},
									"verification_method": {
										Type:        schema.TypeString,
										Optional:    true,
										Computed:    true,
										Description: "Defines whether whether user will receive a link or an OTP during user signup for email verification and password reset for email verification",
									},
									"signup": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Defines signup settings for Email attribute",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"status": {
													Type:        schema.TypeString,
													Optional:    true,
													Computed:    true,
													Description: "Defines signup status for Email Attribute",
												},
												"verification": {
													Type:        schema.TypeList,
													Optional:    true,
													Computed:    true,
													Description: "Defines settings for Verification under Email attribute",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"active": {
																Type:        schema.TypeBool,
																Optional:    true,
																Computed:    true,
																Description: "Defines verification settings for signup attribute",
															},
														},
													},
												},
											},
										},
									},
									"unique": {
										Type:     schema.TypeBool,
										Optional: true,
										Computed: true,
										Description: "If set to false, it allow multiple accounts with the same email address. " +
											"Defaults to `true`. This can only be set when the connection is created: the " +
											"Auth0 Management API does not allow updating it, so changing it on an existing " +
											"connection fails at plan time and requires recreating the connection. The API " +
											"also refuses to add a non-unique email attribute to a connection that does not " +
											"already have one.",
									},
								},
							},
						},
						"username": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    false,
							Description: "Connection Options for User Name Attribute",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"identifier": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Connection options for User Name Attribute Identifier",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"active": {
													Type:        schema.TypeBool,
													Optional:    true,
													Computed:    true,
													Description: "Defines whether UserName attribute is active as an identifier",
												},
												"default_method": {
													Type:        schema.TypeString,
													Optional:    true,
													Computed:    false,
													Description: "Gets and Sets the default authentication method for the username identifier type. Valid value: `password`",
													ValidateFunc: validation.StringInSlice([]string{
														"password",
													}, false),
												},
											},
										},
									},
									"profile_required": {
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
										Description: "Defines whether Profile is required",
									},
									"signup": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Defines signup settings for User Name attribute",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"status": {
													Type:        schema.TypeString,
													Optional:    true,
													Computed:    true,
													Description: "Defines whether User Name attribute is active as an identifier",
												},
											},
										},
									},
									"validation": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Defines validation settings for User Name attribute",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"min_length": {
													Type:        schema.TypeInt,
													Optional:    true,
													Computed:    true,
													Description: "Defines Min Length for User Name attribute",
												},
												"max_length": {
													Type:        schema.TypeInt,
													Optional:    true,
													Computed:    true,
													Description: "Defines Max Length for User Name attribute",
												},
												"allowed_types": {
													Type:        schema.TypeList,
													Optional:    true,
													Computed:    true,
													Description: "Defines allowed types for for UserName attribute",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"email": {
																Type:        schema.TypeBool,
																Optional:    true,
																Computed:    true,
																Description: "One of the allowed types for UserName signup attribute",
															},
															"phone_number": {
																Type:        schema.TypeBool,
																Optional:    true,
																Computed:    true,
																Description: "One of the allowed types for UserName signup attribute",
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
						"phone_number": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    false,
							Description: "Connection Options for Phone Number Attribute",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"identifier": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Connection Options Phone Number Attribute Identifier",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"active": {
													Type:        schema.TypeBool,
													Optional:    true,
													Computed:    true,
													Description: "Defines whether Phone Number attribute is active as an identifier",
												},
												"default_method": {
													Type:        schema.TypeString,
													Optional:    true,
													Computed:    true,
													Description: "Gets and Sets the default authentication method for the phone_number identifier type. Valid values: `password`, `phone_otp`",
													ValidateFunc: validation.StringInSlice([]string{
														"password",
														"phone_otp",
													}, false),
												},
											},
										},
									},
									"profile_required": {
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
										Description: "Defines whether Profile is required",
									},
									"signup": {
										Type:        schema.TypeList,
										Optional:    true,
										Computed:    true,
										Description: "Defines signup settings for Phone Number attribute",
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"status": {
													Type:        schema.TypeString,
													Optional:    true,
													Computed:    true,
													Description: "Defines status of signup for Phone Number attribute ",
												},
												"verification": {
													Type:        schema.TypeList,
													Optional:    true,
													Computed:    true,
													Description: "Defines verification settings for Phone Number attribute",
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"active": {
																Type:        schema.TypeBool,
																Optional:    true,
																Computed:    true,
																Description: "Defines verification settings for Phone Number attribute",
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
					},
				},
			},
			"realm_fallback": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Allows configuration if connections_realm_fallback flag is enabled for the tenant",
			},
			"token_endpoint_auth_method": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Specifies the authentication method for the token endpoint. (Okta/OIDC Connections; SAML Connections (EA only))",
			},
			"token_endpoint_auth_signing_alg": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"RS256", "RS384", "RS512",
					"PS256", "PS384",
					"ES256", "ES384",
				}, false),
				Description: "Specifies the signing algorithm for the token endpoint. (Okta/OIDC Connections; SAML Connections (EA only))",
			},
			"id_token_signed_response_algs": {
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type: schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{
						"RS256", "RS384", "RS512",
						"PS256", "PS384",
						"ES256", "ES384",
					}, false),
				},
				Optional:    true,
				Description: "List of allowed algorithms for the ID token signature. If not set or empty, default algorithm(s) will be applied at runtime. (Okta/OIDC Connections)",
			},
			"token_endpoint_jwtca_aud_format": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"issuer",
					"token_endpoint",
				}, false),
				Description: "Specifies the format of the aud (audience) claim in the JWT for client authentication. Accepted values: 'issuer' or 'token_endpoint'. (Okta/OIDC Connections; SAML Connections (EA only))",
			},
			"id_token_session_expiry_supported": {
				Type:     schema.TypeBool,
				Optional: true,
				Description: "Indicates whether the identity provider supports session expiry via " +
					"the id_token. When true, Auth0 will use the session_expiry claim from the " +
					"upstream IdP's ID token to determine the maximum session lifetime. Only " +
					"applicable for Okta and OIDC connections.",
			},
			"consumer_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Identifies the client to the service provider",
			},
			"consumer_secret": {
				Type:        schema.TypeString,
				Sensitive:   true,
				Optional:    true,
				Description: "Secret used to establish ownership of the consumer key.",
			},
			"request_token_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "URL used to obtain an unauthorized request token.",
			},
			"access_token_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "URL used to exchange a user-authorized request token for an access token.",
			},
			"user_authorization_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "URL used to obtain user authorization.",
			},
			"session_key": {
				Type:        schema.TypeString,
				Sensitive:   true,
				Optional:    true,
				Description: "Session Key for storing the request token.",
			},
			"signature_method": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Signature method used to sign the request",
			},
			"dpop_signing_alg": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice(allowedDPoPSigningAlgorithms, false),
				Description:  "The algorithm used to sign the DPoP proof. Allowed values: " + strings.Join(allowedDPoPSigningAlgorithms, ", ") + ".",
			},
			"password_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Description: "Flexible password policy configuration. Only available for `auth0` strategy connections. " +
					"Cannot be set together with legacy password policy fields (`password_policy`, `password_complexity_options`, " +
					"`password_history`, `password_no_personal_info`, `password_dictionary`).",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"complexity": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "Password complexity requirements.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"min_length": {
										Type:         schema.TypeInt,
										Optional:     true,
										Computed:     true,
										ValidateFunc: validation.IntBetween(1, 72),
										Description:  "Minimum password length. Must be between 1 and 72. Default: 15.",
									},
									"character_types": {
										Type:     schema.TypeSet,
										Optional: true,
										Computed: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
											ValidateFunc: validation.StringInSlice([]string{
												"uppercase", "lowercase", "number", "special",
											}, false),
										},
										Description: "Required character types. Valid values: `uppercase`, `lowercase`, `number`, `special`.",
									},
									"character_type_rule": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"all", "three_of_four",
										}, false),
										Description: "When all 4 character types are specified, determines if all or 3 of 4 are required. " +
											"Possible values: `all`, `three_of_four`. Default: `all`.",
									},
									"identical_characters": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"allow", "block",
										}, false),
										Description: "Controls whether 3+ consecutive identical characters are allowed. " +
											"Possible values: `allow`, `block`. Default: `allow`.",
									},
									"sequential_characters": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"allow", "block",
										}, false),
										Description: "Controls whether sequential characters (abc, 123, etc.) are allowed. " +
											"Possible values: `allow`, `block`. Default: `allow`.",
									},
									"max_length_exceeded": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"truncate", "error",
										}, false),
										Description: "Controls behavior when the password exceeds 72 bytes. " +
											"Possible values: `truncate`, `error`. Default: `error`.",
									},
								},
							},
						},
						"profile_data": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "Personal information restriction policy.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"active": {
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
										Description: "Prevents users from including profile data in passwords.",
									},
									"blocked_fields": {
										Type:        schema.TypeSet,
										Optional:    true,
										Computed:    true,
										Elem:        &schema.Schema{Type: schema.TypeString},
										Description: "User profile fields to block from passwords. Maximum 12 items, each max 100 characters.",
									},
								},
							},
						},
						"history": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "Password history enforcement.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"active": {
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
										Description: "Enables password history checking.",
									},
									"size": {
										Type:         schema.TypeInt,
										Optional:     true,
										Computed:     true,
										ValidateFunc: validation.IntBetween(1, 24),
										Description:  "Number of previous passwords to check against. Must be between 1 and 24. Default: 3.",
									},
								},
							},
						},
						"dictionary": {
							Type:        schema.TypeList,
							Optional:    true,
							Computed:    true,
							MaxItems:    1,
							Description: "Dictionary-based password validation.",
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"active": {
										Type:        schema.TypeBool,
										Optional:    true,
										Computed:    true,
										Description: "Enables dictionary checking.",
									},
									"default": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ValidateFunc: validation.StringInSlice([]string{
											"en_10k", "en_100k",
										}, false),
										Description: "Default dictionary to use. Possible values: `en_10k`, `en_100k`. Default: `en_100k`.",
									},
									"custom": {
										Type:        schema.TypeSet,
										Optional:    true,
										Computed:    true,
										Elem:        &schema.Schema{Type: schema.TypeString},
										Description: "Custom list of disallowed terms.",
									},
								},
							},
						},
					},
				},
			},
		},
	},
}

// otpChannelSettingsSchema returns the one-time password settings schema for a
// single delivery channel (`email` or `phone`) of a database (`auth0` strategy)
// connection. The channel name is used to populate the block description.
func otpChannelSettingsSchema(channel string) *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		MaxItems:    1,
		Optional:    true,
		Description: "One-time password settings for the " + channel + " delivery channel.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"otp_length": {
					Type:         schema.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(4, 48),
					Description: "Number of digits in the generated one-time password. " +
						"Must be between 4 and 48. Defaults to 6 if not set.",
				},
				"otp_expiry": {
					Type:         schema.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(60, 86400),
					Description: "Number of seconds before the one-time password expires. " +
						"Must be between 60 and 86400. Defaults to 900 if not set.",
				},
			},
		},
	}
}

var authenticationSchema = &schema.Schema{
	Type:     schema.TypeList,
	Optional: true,
	Computed: true,
	MaxItems: 1,
	Description: "Configure the purpose of a connection to be used for authentication during login." +
		"**Note:** Once configured, removing this block from your configuration is a no-op and will " +
		"not disable the purpose on the connection; set `active` to `false` explicitly to deactivate it.",
	Elem: &schema.Resource{
		Schema: map[string]*schema.Schema{
			"active": {
				Type:     schema.TypeBool,
				Required: true,
			},
		},
	},
}

var connectedAccountsSchema = &schema.Schema{
	Type:     schema.TypeList,
	Optional: true,
	Computed: true,
	MaxItems: 1,
	Description: "Configure the purpose of a connection to be used for connected accounts and Token Vault." +
		"**Note:** Once configured, removing this block from your configuration is a no-op and will " +
		"not disable the purpose on the connection; set `active` to `false` explicitly to deactivate it.",
	Elem: &schema.Resource{
		Schema: map[string]*schema.Schema{
			"active": {
				Type:     schema.TypeBool,
				Required: true,
			},
		},
	},
}

var crossAppAccessRequestingAppSchema = &schema.Schema{
	Type:     schema.TypeList,
	Optional: true,
	Computed: true,
	MaxItems: 1,
	Description: "Configure the purpose of a connection to be used as a requesting application " +
		"authorization server for Cross-App Access (XAA). This is an Early Access feature. " +
		"Only supported on " +
		"`oidc`, `okta` and `samlp` strategy connections. " +
		"**Note:** Once configured, removing this block from your configuration is a no-op and will " +
		"not disable the purpose on the connection; set `active` to `false` explicitly to deactivate it. (EA Only)",
	Elem: &schema.Resource{
		Schema: map[string]*schema.Schema{
			"active": {
				Type:     schema.TypeBool,
				Required: true,
			},
		},
	},
}

var crossAppAccessResourceAppSchema = &schema.Schema{
	Type:        schema.TypeList,
	Optional:    true,
	MaxItems:    1,
	Description: "Resource App settings that apply to this connection. (EA only)",
	Elem: &schema.Resource{
		Schema: map[string]*schema.Schema{
			"status": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"enabled", "disabled"}, false),
				Description:  "Whether the connection acts as a Cross App Access resource application. One of `enabled` or `disabled`. (EA only)",
			},
		},
	},
}

// oidcMetadataServerDefaults are the keys the API adds to options.oidc_metadata on
// oidc and okta connections, defaulted to false, when the uploaded document omits
// them. They stay settable: sending true preserves true. Samlp never gains them.
var oidcMetadataServerDefaults = []string{
	"claims_parameter_supported",
	"request_parameter_supported",
	"request_uri_parameter_supported",
	"require_request_uri_registration",
}

// dropFalseOIDCMetadataServerDefaults removes the server defaults above from doc where
// the value is false, meaning the API defaulted it in rather than being asked for it.
// A default returned as true is real drift and is kept, per the U_TRUE API behaviour.
func dropFalseOIDCMetadataServerDefaults(doc map[string]interface{}) {
	for _, key := range oidcMetadataServerDefaults {
		if defaulted, isBool := doc[key].(bool); isBool && !defaulted {
			delete(doc, key)
		}
	}
}

// suppressOIDCMetadataDiff is structure.SuppressJsonDiff plus tolerance for the server
// defaults above, applied to both sides so it holds whichever side carries them: state
// after an import, or the configuration when a practitioner writes one out explicitly.
// Every other difference stays visible, including a removed key, since the API replaces
// the document wholesale.
func suppressOIDCMetadataDiff(_, oldValue, newValue string, _ *schema.ResourceData) bool {
	stateDoc, err := structure.ExpandJsonFromString(oldValue)
	if err != nil {
		return false
	}

	configDoc, err := structure.ExpandJsonFromString(newValue)
	if err != nil {
		return false
	}

	dropFalseOIDCMetadataServerDefaults(stateDoc)
	dropFalseOIDCMetadataServerDefaults(configDoc)

	return reflect.DeepEqual(stateDoc, configDoc)
}

// suppressPasswordPolicyNoneDiff hides the difference between a configured "none" and the
// empty value read back for it, because the API stores "none" as null. A connection that
// uses password_options also reads back empty, so the difference stays visible there. On
// create the value also stays visible; expand sends it from the raw configuration either way.
func suppressPasswordPolicyNoneDiff(_, oldValue, newValue string, data *schema.ResourceData) bool {
	if data.Id() == "" || oldValue != "" || newValue != "none" {
		return false
	}

	storedPasswordOptions, _ := data.GetChange("options.0.password_options")
	passwordOptions, ok := storedPasswordOptions.([]interface{})

	return !ok || len(passwordOptions) == 0
}
