---
page_title: "Resource: auth0_client"
description: |-
  With this resource, you can set up applications that use Auth0 for authentication and configure allowed callback URLs and secrets for these applications.
---

# Resource: auth0_client

With this resource, you can set up applications that use Auth0 for authentication and configure allowed callback URLs and secrets for these applications.

## Example Usage

```terraform
resource "auth0_client" "my_client" {
  name                                = "Application - Acceptance Test"
  description                         = "Test Applications Long Description"
  app_type                            = "non_interactive"
  compliance_level                    = "none"
  custom_login_page_on                = true
  is_first_party                      = true
  is_token_endpoint_ip_header_trusted = true
  oidc_conformant                     = false
  callbacks                           = ["https://example.com/callback"]
  allowed_origins                     = ["https://example.com"]
  allowed_logout_urls                 = ["https://example.com"]
  web_origins                         = ["https://example.com"]
  require_proof_of_possession         = false

  grant_types = [
    "authorization_code",
    "implicit",
    "password",
    "refresh_token",
    "client_credentials",
    "urn:openid:params:grant-type:ciba",
    "urn:ietf:params:oauth:grant-type:device_code",
    "http://auth0.com/oauth/grant-type/password-realm",
    "http://auth0.com/oauth/grant-type/passwordless/otp",
    "urn:okta:params:oauth:grant-type:webauthn",
    "urn:auth0:params:oauth:grant-type:token-exchange:federated-connection-access-token"
  ]

  async_approval_notification_channels = [
    "guardian-push",
    "email"
  ]

  client_metadata = {
    foo = "zoo"
  }

  jwt_configuration {
    lifetime_in_seconds = 300
    secret_encoded      = true
    alg                 = "RS256"
    scopes = {
      foo = "bar"
    }
  }

  refresh_token {
    leeway          = 0
    token_lifetime  = 2592000
    rotation_type   = "rotating"
    expiration_type = "expiring"
  }

  mobile {
    ios {
      team_id               = "9JA89QQLNQ"
      app_bundle_identifier = "com.my.bundle.id"
    }
  }

  addons {
    samlp {
      audience = "https://example.com/saml"
      issuer   = "https://example.com"
      mappings = {
        email = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"
        name  = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"
      }
      create_upn_claim                   = false
      passthrough_claims_with_no_mapping = false
      map_unknown_claims_as_is           = false
      map_identities                     = false
      name_identifier_format             = "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent"
      name_identifier_probes = [
        "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"
      ]
      signing_cert = "-----BEGIN PUBLIC KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"
    }
  }
}


resource "auth0_client" "my_client" {
  name     = "Acceptance Test - Mobile"
  app_type = "native"

  mobile {
    android {
      app_package_name         = "com.example"
      sha256_cert_fingerprints = ["DE:AD:BE:EF"]
    }

    ios {
      team_id               = "9JA89QQLNQ"
      app_bundle_identifier = "com.my.bundle.id"
    }
  }

  native_social_login {
    apple {
      enabled = true
    }
    facebook {
      enabled = false
    }
    google {
      enabled = true
    }
  }
}

resource "auth0_resource_server" "my_api" {
  name       = "My API"
  identifier = "https://api.example.com"
}

resource "auth0_client" "mcp_server" {
  depends_on = [auth0_resource_server.my_api]

  name                       = "My MCP Server"
  app_type                   = "resource_server"
  is_first_party             = true
  oidc_conformant            = true
  resource_server_identifier = auth0_resource_server.my_api.identifier

  # Anonymous Sessions is an Early Access feature.
  anonymous_sessions {
    active = true
  }

  token_exchange {
    allow_any_profile_of_type = ["on_behalf_of_token_exchange"]
  }
}

resource "auth0_client" "member_management" {
  name = "My Member Management Client"

  # Available in Early Access (EA). Requires the my_org_member_management_ea feature flag.
  my_organization_configuration {
    allowed_strategies           = ["oidc", "samlp"]
    connection_deletion_behavior = "allow"

    enforce_permission_ceiling          = true
    enforce_self_assignment_restriction = true
  }
}

resource "auth0_agent" "linked" {
  name = "My Linked Agent"
}

resource "auth0_client" "agent_linked" {
  name     = "My Agent Linked Client"
  app_type = "non_interactive"

  # Available in Early Access (EA). Reference the agent as `auth0_agent.<name>.id`
  # so the client is unlinked before the agent is deleted.
  agent_id = auth0_agent.linked.id
}

# Requires an OIDC conformant client. Third-party clients are always OIDC conformant.
resource "auth0_client" "third_party_scopes" {
  name           = "My Third-Party Client"
  app_type       = "regular_web"
  is_first_party = false

  oidc_support {
    is_allowed     = true
    allowed_scopes = ["profile", "email"]
  }
}

resource "auth0_client" "third_party_all_scopes" {
  name           = "My Third-Party Client With All Scopes"
  app_type       = "regular_web"
  is_first_party = false

  oidc_support {
    is_allowed       = true
    allow_all_scopes = true
  }
}

resource "auth0_client" "google_streamlined_linking" {
  name            = "Google Streamlined Linking Client"
  app_type        = "regular_web"
  is_first_party  = true
  oidc_conformant = true

  google_account_linking {
    allow_streamlined_linking = true
  }
}

# A Workload Federation client authenticates with a token from a workload identity issuer. (EA only)
resource "auth0_workload_identity_issuer" "github_actions" {
  issuer   = "https://token.actions.githubusercontent.com"
  jwks_uri = "https://token.actions.githubusercontent.com/.well-known/jwks"
}

resource "auth0_client" "workload_federation" {
  name     = "My Workload Federation Client"
  app_type = "non_interactive"

  client_authentication_methods {
    workload_federation {
      issuer_id = auth0_workload_identity_issuer.github_actions.id

      rules {
        claim   = "subject"
        pattern = "repo:my-org/*"
      }
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) Name of the client.

### Optional

- `addons` (Block List, Max: 1) Addons enabled for this client and their associated configurations. (see [below for nested schema](#nestedblock--addons))
- `agent_id` (String) The ID of the agent (`auth0_agent`) this client is linked to (EA Only). Reference it as `auth0_agent.<name>.id` so that the client is unlinked before the agent is deleted. Removing the attribute unlinks the client, including a link made outside Terraform. Requires the `update:clients` and `update:agents` scopes.
- `allowed_clients` (List of String) List of applications ID's that will be allowed to make delegation request. By default, all applications will be allowed.
- `allowed_logout_urls` (List of String) URLs that Auth0 may redirect to after logout.
- `allowed_origins` (List of String) URLs that represent valid origins for cross-origin resource sharing. By default, all your callback URLs will be allowed.
- `anonymous_sessions` (Block List, Max: 1) Anonymous Sessions settings for the client. Removing this block clears the setting on the API. (EA only) (see [below for nested schema](#nestedblock--anonymous_sessions))
- `app_type` (String) Type of application the client represents. Possible values are: `native`, `spa`, `regular_web`, `non_interactive`, `resource_server`,`sso_integration`. Specific SSO integrations types accepted as well are: `rms`, `box`, `cloudbees`, `concur`, `dropbox`, `mscrm`, `echosign`, `egnyte`, `newrelic`, `office365`, `salesforce`, `sentry`, `sharepoint`, `slack`, `springcm`, `zendesk`, `zoom`, `express_configuration`. Defaults to `non_interactive` when `client_authentication_methods.workload_federation` is set.
- `async_approval_notification_channels` (List of String) List of notification channels enabled for CIBA (Client-Initiated Backchannel Authentication) requests initiated by this client. Valid values are `guardian-push`, `email`, and `my-account`.The order is significant as this is the order in which notification channels will be evaluated.
- `b2b_integration_configuration` (Block List, Max: 1) Configuration for B2B Integration (Enterprise Connect) clients. Contents can be updated in place, but adding or removing whole block forces client recreation. (EA only) (see [below for nested schema](#nestedblock--b2b_integration_configuration))
- `callbacks` (List of String) URLs that Auth0 may call back to after a user authenticates for the client. Make sure to specify the protocol (https://) otherwise the callback may fail in some cases. With the exception of custom URI schemes for native clients, all callbacks should use protocol https://.
- `client_aliases` (List of String) List of audiences/realms for SAML protocol. Used by the wsfed addon.
- `client_authentication_methods` (Block List, Max: 1) Currently this block supports methods that Auth0 accepts only during client creation. All other client authentication methods are managed in the `auth0_client_credentials` resource. (see [below for nested schema](#nestedblock--client_authentication_methods))
- `client_id` (String) The ID of the client. If not provided, Auth0 will generate one automatically. Use this to specify a custom client ID for migration or tenant-copy scenarios. Requires feature flag to be enabled on the tenant.
- `client_metadata` (Map of String) Metadata associated with the client, in the form of an object with string values (max 255 chars). Maximum of 10 metadata properties allowed. Field names (max 255 chars) are alphanumeric and may only include the following special characters: `:,-+=_*?"/\()<>@ [Tab] [Space]`.
- `compliance_level` (String) Defines the compliance level for this client, which may restrict it's capabilities. Can be one of `none`, `fapi1_adv_pkj_par`, `fapi1_adv_mtls_par`.
- `cross_origin_auth` (Boolean) Whether this client can be used to make cross-origin authentication requests (`true`) or it is not allowed to make such requests (`false`).
- `cross_origin_loc` (String) URL of the location in your site where the cross-origin verification takes place for the cross-origin auth flow when performing authentication in your own domain instead of Auth0 Universal Login page.
- `custom_login_page` (String) The content (HTML, CSS, JS) of the custom login page.
- `custom_login_page_on` (Boolean) Indicates whether a custom login page is to be used.
- `default_organization` (Block List, Max: 1) Configure and associate an organization with the Client (see [below for nested schema](#nestedblock--default_organization))
- `description` (String) Description of the purpose of the client.
- `encryption_key` (Map of String) Encryption used for WS-Fed responses with this client.
- `express_configuration` (Block List, Max: 1) Express Configuration settings for the client. Used with OIN Express Configuration. (see [below for nested schema](#nestedblock--express_configuration))
- `fedcm_login` (Block List, Max: 1) Federated Credential Management (FedCM) configuration. (EA only) (see [below for nested schema](#nestedblock--fedcm_login))
- `form_template` (String) HTML form template to be used for WS-Federation.
- `google_account_linking` (Block List, Max: 1) Configures Google account linking for this client (EA only). (see [below for nested schema](#nestedblock--google_account_linking))
- `grant_types` (List of String) Types of grants that this client is authorized to use.
- `identity_assertion_authorization_grant` (Block List, Max: 1) Configures the client to participate in the Identity Assertion Authorization Grant (ID-JAG) exchange, used for Cross App Access (XAA). (EA only) (see [below for nested schema](#nestedblock--identity_assertion_authorization_grant))
- `initiate_login_uri` (String) Initiate login URI. Must be HTTPS or an empty string. May contain Auth0 dynamic login URI placeholders such as `{organization.metadata.public_login_host}` or `{custom_domain.metadata.public_app_host}`, which are resolved by Auth0 at request time. See https://auth0.com/docs/get-started/applications/application-settings.
- `is_first_party` (Boolean) Indicates whether this client is a first-party client.
- `is_token_endpoint_ip_header_trusted` (Boolean) Indicates whether the token endpoint IP header is trusted. Requires the authentication method to be set to `client_secret_post` or `client_secret_basic`. Setting this property when creating the resource, will default the authentication method to `client_secret_post`. To change the authentication method to `client_secret_basic` use the `auth0_client_credentials` resource.
- `jwt_configuration` (Block List, Max: 1) Configuration settings for the JWTs issued for this client. (see [below for nested schema](#nestedblock--jwt_configuration))
- `logo_uri` (String) URL of the logo for the client. Recommended size is 150px x 150px. If none is set, the default badge for the application type will be shown.
- `mobile` (Block List, Max: 1) Additional configuration for native mobile apps. (see [below for nested schema](#nestedblock--mobile))
- `my_organization_configuration` (Block List, Max: 1) Configuration for self-service organization features, controlling how organizations are created and managed for this client. (see [below for nested schema](#nestedblock--my_organization_configuration))
- `native_social_login` (Block List, Max: 1) Configuration settings to toggle native social login for mobile native applications. Once this is set it must stay set, with both resources set to `false` in order to change the `app_type`. (see [below for nested schema](#nestedblock--native_social_login))
- `oidc_backchannel_logout_urls` (Set of String, Deprecated) Set of URLs that are valid to call back from Auth0 for OIDC backchannel logout. Currently only one URL is allowed.
- `oidc_conformant` (Boolean) Indicates whether this client will conform to strict OIDC specifications.
- `oidc_logout` (Block List, Max: 1) Configure OIDC logout for the Client (see [below for nested schema](#nestedblock--oidc_logout))
- `oidc_support` (Block List, Max: 1) Controls which optional OIDC scopes the client may request. Requires `oidc_conformant` to be `true`. Auth0 replaces the whole object on every write and cannot clear a stored value on an OIDC conformant client, so removing this block stops Terraform from managing it and does not reset the setting on the API. Setting `oidc_conformant` to `false` while this block is not configured clears it. (see [below for nested schema](#nestedblock--oidc_support))
- `organization_discovery_methods` (List of String) Methods for discovering organizations during the pre_login_prompt. Can include `email` (allows users to find their organization by entering their email address) and/or `organization_name` (requires users to enter the organization name directly). These methods can be combined. Setting this property requires that `organization_require_behavior` is set to `pre_login_prompt`. For clients that set `b2b_integration_configuration`, server-side defaults the values when this is not specified; Set to `[]` (empty array) to clear the values.
- `organization_require_behavior` (String) Defines how to proceed during an authentication transaction when `organization_usage = "require"`. Can be `no_prompt` (default), `pre_login_prompt` or  `post_login_prompt`.
- `organization_usage` (String) Defines how to proceed during an authentication transaction with regards to an organization. Can be `deny` (default), `allow` or `require`.
- `redirection_policy` (String) Controls whether Auth0 redirects users to the application's callback URL on authentication errors or in email verification flows.Allowed values: `allow_always` or `open_redirect_protection`.
- `refresh_token` (Block List, Max: 1) Configuration settings for the refresh tokens issued for this client. (see [below for nested schema](#nestedblock--refresh_token))
- `require_proof_of_possession` (Boolean) Makes the use of Proof-of-Possession mandatory for this client.
- `require_pushed_authorization_requests` (Boolean) Makes the use of Pushed Authorization Requests mandatory for this client. This feature currently needs to be enabled on the tenant in order to make use of it.
- `resource_server_identifier` (String) The identifier of a resource server that client is associated withThis property can be sent only when app_type=resource_server.This property can not be changed, once the client is created.
- `session_transfer` (Block List, Max: 1) (see [below for nested schema](#nestedblock--session_transfer))
- `skip_non_verifiable_callback_uri_confirmation_prompt` (String) Indicates whether the confirmation prompt appears when using non-verifiable callback URIs. Set to true to skip the prompt, false to show it, or null to unset. Accepts (true/false/null) or ("true"/"false"/"null")
- `sso` (Boolean) Applies only to SSO clients and determines whether Auth0 will handle Single Sign-On (true) or whether the identity provider will (false).
- `sso_disabled` (Boolean) Indicates whether or not SSO is disabled.
- `third_party_security_mode` (String) Security mode for third-party clients. Allowed values: `strict` or `permissive`.
- `token_exchange` (Block List, Max: 1) Allows configuration for token exchange (see [below for nested schema](#nestedblock--token_exchange))
- `token_quota` (Block List, Max: 1) The token quota configuration. (see [below for nested schema](#nestedblock--token_quota))
- `web_origins` (List of String) URLs that represent valid web origins for use with web message response mode.

### Read-Only

- `external_client_id` (String) The URL of the Client ID Metadata Document. Only present for CIMD-registered clients.
- `external_metadata_created_by` (String) Who created the external metadata client: `admin` (via Management API), `client` (self-registered), or `unknown`.
- `external_metadata_status` (String) Whether Auth0 can resolve the Client ID Metadata Document from its cache or the document URL: `available` or `unavailable` (EA only). Only present for CIMD-registered clients.
- `external_metadata_type` (String) Type of external metadata. Value is `cimd` for CIMD-registered clients.
- `id` (String) The ID of this resource.
- `jwks_uri` (String) URL for the JSON Web Key Set (JWKS) containing the public keys used for `private_key_jwt` authentication. Only present for CIMD clients using `private_key_jwt` authentication.
- `signing_keys` (List of Map of String, Sensitive) List containing a map of the public cert of the signing key and the public cert of the signing key in PKCS7.

<a id="nestedblock--addons"></a>
### Nested Schema for `addons`

Optional:

- `aws` (Block List, Max: 1) AWS Addon configuration. (see [below for nested schema](#nestedblock--addons--aws))
- `azure_blob` (Block List, Max: 1) Azure Blob Storage Addon configuration. (see [below for nested schema](#nestedblock--addons--azure_blob))
- `azure_sb` (Block List, Max: 1) Azure Storage Bus Addon configuration. (see [below for nested schema](#nestedblock--addons--azure_sb))
- `box` (Block List, Max: 1) Box SSO indicator (no configuration settings needed for Box SSO). (see [below for nested schema](#nestedblock--addons--box))
- `cloudbees` (Block List, Max: 1) CloudBees SSO indicator (no configuration settings needed for CloudBees SSO). (see [below for nested schema](#nestedblock--addons--cloudbees))
- `concur` (Block List, Max: 1) Concur SSO indicator (no configuration settings needed for Concur SSO). (see [below for nested schema](#nestedblock--addons--concur))
- `dropbox` (Block List, Max: 1) Dropbox SSO indicator (no configuration settings needed for Dropbox SSO). (see [below for nested schema](#nestedblock--addons--dropbox))
- `echosign` (Block List, Max: 1) Adobe EchoSign SSO configuration. (see [below for nested schema](#nestedblock--addons--echosign))
- `egnyte` (Block List, Max: 1) Egnyte SSO configuration. (see [below for nested schema](#nestedblock--addons--egnyte))
- `firebase` (Block List, Max: 1) Google Firebase addon configuration. (see [below for nested schema](#nestedblock--addons--firebase))
- `layer` (Block List, Max: 1) Layer addon configuration. (see [below for nested schema](#nestedblock--addons--layer))
- `mscrm` (Block List, Max: 1) Microsoft Dynamics CRM SSO configuration. (see [below for nested schema](#nestedblock--addons--mscrm))
- `newrelic` (Block List, Max: 1) New Relic SSO configuration. (see [below for nested schema](#nestedblock--addons--newrelic))
- `office365` (Block List, Max: 1) Microsoft Office 365 SSO configuration. (see [below for nested schema](#nestedblock--addons--office365))
- `rms` (Block List, Max: 1) Active Directory Rights Management Service SSO configuration. (see [below for nested schema](#nestedblock--addons--rms))
- `salesforce` (Block List, Max: 1) Salesforce SSO configuration. (see [below for nested schema](#nestedblock--addons--salesforce))
- `salesforce_api` (Block List, Max: 1) Salesforce API addon configuration. (see [below for nested schema](#nestedblock--addons--salesforce_api))
- `salesforce_sandbox_api` (Block List, Max: 1) Salesforce Sandbox addon configuration. (see [below for nested schema](#nestedblock--addons--salesforce_sandbox_api))
- `samlp` (Block List, Max: 1) Configuration settings for a SAML add-on. (see [below for nested schema](#nestedblock--addons--samlp))
- `sap_api` (Block List, Max: 1) SAP API addon configuration. (see [below for nested schema](#nestedblock--addons--sap_api))
- `sentry` (Block List, Max: 1) Sentry SSO configuration. (see [below for nested schema](#nestedblock--addons--sentry))
- `sharepoint` (Block List, Max: 1) SharePoint SSO configuration. (see [below for nested schema](#nestedblock--addons--sharepoint))
- `slack` (Block List, Max: 1) Slack team or workspace name usually first segment in your Slack URL, for example `https://acme-org.slack.com` would be `acme-org`. (see [below for nested schema](#nestedblock--addons--slack))
- `springcm` (Block List, Max: 1) SpringCM SSO configuration. (see [below for nested schema](#nestedblock--addons--springcm))
- `sso_integration` (Block List, Max: 1) Generic SSO configuration. (see [below for nested schema](#nestedblock--addons--sso_integration))
- `wams` (Block List, Max: 1) Windows Azure Mobile Services addon configuration. (see [below for nested schema](#nestedblock--addons--wams))
- `wsfed` (Block List, Max: 1) WS-Fed (WIF) addon indicator. Actual configuration is stored in `callback` and `client_aliases` properties on the client. (see [below for nested schema](#nestedblock--addons--wsfed))
- `zendesk` (Block List, Max: 1) Zendesk SSO configuration. (see [below for nested schema](#nestedblock--addons--zendesk))
- `zoom` (Block List, Max: 1) Zoom SSO configuration. (see [below for nested schema](#nestedblock--addons--zoom))

<a id="nestedblock--addons--aws"></a>
### Nested Schema for `addons.aws`

Optional:

- `lifetime_in_seconds` (Number) AWS token lifetime in seconds.
- `principal` (String) AWS principal ARN, for example `arn:aws:iam::010616021751:saml-provider/idpname`.
- `role` (String) AWS role ARN, for example `arn:aws:iam::010616021751:role/foo`.


<a id="nestedblock--addons--azure_blob"></a>
### Nested Schema for `addons.azure_blob`

Optional:

- `account_name` (String) Your Azure storage account name. Usually first segment in your Azure storage URL, for example `https://acme-org.blob.core.windows.net` would be the account name `acme-org`.
- `blob_delete` (Boolean) Indicates if the issued token has permission to delete the blob.
- `blob_name` (String) Entity to request a token for, such as `my-blob`. If blank the computed SAS will apply to the entire storage container.
- `blob_read` (Boolean) Indicates if the issued token has permission to read the content, properties, metadata and block list. Use the blob as the source of a copy operation.
- `blob_write` (Boolean) Indicates if the issued token has permission to create or write content, properties, metadata, or block list. Snapshot or lease the blob. Resize the blob (page blob only). Use the blob as the destination of a copy operation within the same account.
- `container_delete` (Boolean) Indicates if issued token has permission to delete any blob in the container.
- `container_list` (Boolean) Indicates if the issued token has permission to list blobs in the container.
- `container_name` (String) Container to request a token for, such as `my-container`.
- `container_read` (Boolean) Indicates if the issued token has permission to read the content, properties, metadata or block list of any blob in the container. Use any blob in the container as the source of a copy operation.
- `container_write` (Boolean) Indicates that for any blob in the container if the issued token has permission to create or write content, properties, metadata, or block list. Snapshot or lease the blob. Resize the blob (page blob only). Use the blob as the destination of a copy operation within the same account.
- `expiration` (Number) Expiration in minutes for the generated token (default of 5 minutes).
- `signed_identifier` (String) Shared access policy identifier defined in your storage account resource.
- `storage_access_key` (String, Sensitive) Access key associated with this storage account.


<a id="nestedblock--addons--azure_sb"></a>
### Nested Schema for `addons.azure_sb`

Optional:

- `entity_path` (String) Entity you want to request a token for, such as `my-queue`.
- `expiration` (Number) Optional expiration in minutes for the generated token. Defaults to 5 minutes.
- `namespace` (String) Your Azure Service Bus namespace. Usually the first segment of your Service Bus URL (for example `https://acme-org.servicebus.windows.net` would be `acme-org`).
- `sas_key` (String, Sensitive) Primary Key associated with your shared access policy.
- `sas_key_name` (String) Your shared access policy name defined in your Service Bus entity.


<a id="nestedblock--addons--box"></a>
### Nested Schema for `addons.box`


<a id="nestedblock--addons--cloudbees"></a>
### Nested Schema for `addons.cloudbees`


<a id="nestedblock--addons--concur"></a>
### Nested Schema for `addons.concur`


<a id="nestedblock--addons--dropbox"></a>
### Nested Schema for `addons.dropbox`


<a id="nestedblock--addons--echosign"></a>
### Nested Schema for `addons.echosign`

Optional:

- `domain` (String) Your custom domain found in your EchoSign URL, for example `https://acme-org.echosign.com` would be `acme-org`.


<a id="nestedblock--addons--egnyte"></a>
### Nested Schema for `addons.egnyte`

Optional:

- `domain` (String) Your custom domain found in your Egnyte URL, for example `https://acme-org.echosign.com` would be `acme-org`.


<a id="nestedblock--addons--firebase"></a>
### Nested Schema for `addons.firebase`

Optional:

- `client_email` (String) ID of the Service Account you have created (shown as `client_email` in the generated JSON file, SDK v3+ tokens only).
- `lifetime_in_seconds` (Number) Optional expiration in seconds for the generated token. Defaults to 3600 seconds (SDK v3+ tokens only).
- `private_key` (String, Sensitive) Private Key for signing the token (SDK v3+ tokens only).
- `private_key_id` (String, Sensitive) Optional ID of the private key to obtain the `kid` header claim from the issued token (SDK v3+ tokens only).
- `secret` (String, Sensitive) Google Firebase Secret. (SDK v2 only).


<a id="nestedblock--addons--layer"></a>
### Nested Schema for `addons.layer`

Required:

- `key_id` (String, Sensitive) Authentication Key identifier used to sign the Layer token.
- `private_key` (String, Sensitive) Private key for signing the Layer token.
- `provider_id` (String) Provider ID of your Layer account.

Optional:

- `expiration` (Number) Optional expiration in minutes for the generated token. Defaults to 5 minutes.
- `principal` (String) Name of the property used as the unique user ID in Layer. If not specified `user_id` is used.


<a id="nestedblock--addons--mscrm"></a>
### Nested Schema for `addons.mscrm`

Optional:

- `url` (String) Microsoft Dynamics CRM application URL.


<a id="nestedblock--addons--newrelic"></a>
### Nested Schema for `addons.newrelic`

Optional:

- `account` (String) Your New Relic Account ID found in your New Relic URL after the `/accounts/` path, for example `https://rpm.newrelic.com/accounts/123456/query` would be `123456`.


<a id="nestedblock--addons--office365"></a>
### Nested Schema for `addons.office365`

Optional:

- `connection` (String) Optional Auth0 database connection for testing an already-configured Office 365 tenant.
- `domain` (String) Your Office 365 domain name, for example `acme-org.com`.


<a id="nestedblock--addons--rms"></a>
### Nested Schema for `addons.rms`

Optional:

- `url` (String) URL of your Rights Management Server. It can be internal or external, but users will have to be able to reach it.


<a id="nestedblock--addons--salesforce"></a>
### Nested Schema for `addons.salesforce`

Optional:

- `entity_id` (String) Arbitrary logical URL that identifies the Saleforce resource, for example `https://acme-org.com`.


<a id="nestedblock--addons--salesforce_api"></a>
### Nested Schema for `addons.salesforce_api`

Optional:

- `client_id` (String, Sensitive) Consumer Key assigned by Salesforce to the Connected App.
- `community_name` (String) Community name.
- `community_url_section` (String) Community URL section.
- `principal` (String, Sensitive) Name of the property in the user object that maps to a Salesforce username, for example `email`.


<a id="nestedblock--addons--salesforce_sandbox_api"></a>
### Nested Schema for `addons.salesforce_sandbox_api`

Optional:

- `client_id` (String, Sensitive) Consumer Key assigned by Salesforce to the Connected App.
- `community_name` (String) Community name.
- `community_url_section` (String) Community URL section.
- `principal` (String, Sensitive) Name of the property in the user object that maps to a Salesforce username, for example `email`.


<a id="nestedblock--addons--samlp"></a>
### Nested Schema for `addons.samlp`

Optional:

- `audience` (String) Audience of the SAML Assertion. Default will be the Issuer on SAMLRequest.
- `authn_context_class_ref` (String) Class reference of the authentication context.
- `binding` (String) Protocol binding used for SAML logout responses.
- `create_upn_claim` (Boolean) Indicates whether a UPN claim should be created.
- `destination` (String) Destination of the SAML Response. If not specified, it will be `AssertionConsumerUrl` of SAMLRequest or callback URL if there was no SAMLRequest.
- `digest_algorithm` (String) Algorithm used to calculate the digest of the SAML Assertion or response. Options include `sha1` and `sha256`.
- `flexible_mappings` (String) This is a supporting attribute to `mappings` field.Please note this is an experimental field. It should only be used when needed to send a map with keys as slices.
- `include_attribute_name_format` (Boolean) Indicates whether or not we should infer the NameFormat based on the attribute name. If set to `false`, the attribute NameFormat is not set in the assertion.
- `issuer` (String) Issuer of the SAML Assertion.
- `lifetime_in_seconds` (Number) Number of seconds during which the token is valid.
- `logout` (Block List, Max: 1) Configuration settings for logout. (see [below for nested schema](#nestedblock--addons--samlp--logout))
- `map_identities` (Boolean) Indicates whether or not to add additional identity information in the token, such as the provider used and the `access_token`, if available.
- `map_unknown_claims_as_is` (Boolean) Indicates whether to add a prefix of `http://schema.auth0.com` to any claims that are not mapped to the common profile when passed through in the output assertion.
- `mappings` (Map of String) Mappings between the Auth0 user profile property name (`name`) and the output attributes on the SAML attribute in the assertion (`value`).
- `name_identifier_format` (String) Format of the name identifier.
- `name_identifier_probes` (List of String) Attributes that can be used for Subject/NameID. Auth0 will try each of the attributes of this array in order and use the first value it finds.
- `passthrough_claims_with_no_mapping` (Boolean) Indicates whether or not to passthrough claims that are not mapped to the common profile in the output assertion.
- `recipient` (String) Recipient of the SAML Assertion (SubjectConfirmationData). Default is `AssertionConsumerUrl` on SAMLRequest or callback URL if no SAMLRequest was sent.
- `sign_response` (Boolean) Indicates whether or not the SAML Response should be signed instead of the SAML Assertion.
- `signature_algorithm` (String) Algorithm used to sign the SAML Assertion or response. Options include `rsa-sha1` and `rsa-sha256`.
- `signing_cert` (String) Optionally indicates the public key certificate used to validate SAML requests. If set, SAML requests will be required to be signed. A sample value would be `-----BEGIN PUBLIC KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n`.
- `typed_attributes` (Boolean) Indicates whether or not we should infer the `xs:type` of the element. Types include `xs:string`, `xs:boolean`, `xs:double`, and `xs:anyType`. When set to `false`, all `xs:type` are `xs:anyType`.

<a id="nestedblock--addons--samlp--logout"></a>
### Nested Schema for `addons.samlp.logout`

Optional:

- `callback` (String) The service provider (client application)'s Single Logout Service URL, where Auth0 will send logout requests and responses.
- `slo_enabled` (Boolean) Controls whether Auth0 should notify service providers of session termination.



<a id="nestedblock--addons--sap_api"></a>
### Nested Schema for `addons.sap_api`

Optional:

- `client_id` (String) If activated in the OAuth 2.0 client configuration (transaction `SOAUTH2) the SAML attribute `client_id` must be set and equal the `client_id` form parameter of the access token request.
- `name_identifier_format` (String) NameID element of the Subject which can be used to express the user's identity. Defaults to `urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified`.
- `scope` (String) Requested scope for SAP APIs.
- `service_password` (String, Sensitive) Service account password to use to authenticate API calls to the token endpoint.
- `token_endpoint_url` (String) The OAuth2 token endpoint URL of your SAP OData server.
- `username_attribute` (String) Name of the property in the user object that maps to a SAP username, for example `email`.


<a id="nestedblock--addons--sentry"></a>
### Nested Schema for `addons.sentry`

Optional:

- `base_url` (String) URL prefix only if running Sentry Community Edition, otherwise leave empty.
- `org_slug` (String) Generated slug for your Sentry organization. Found in your Sentry URL, for example `https://sentry.acme.com/acme-org/` would be `acme-org`.


<a id="nestedblock--addons--sharepoint"></a>
### Nested Schema for `addons.sharepoint`

Optional:

- `external_url` (List of String) External SharePoint application URLs if exposed to the Internet.
- `url` (String) Internal SharePoint application URL.


<a id="nestedblock--addons--slack"></a>
### Nested Schema for `addons.slack`

Optional:

- `team` (String) Slack team name.


<a id="nestedblock--addons--springcm"></a>
### Nested Schema for `addons.springcm`

Optional:

- `acs_url` (String) SpringCM ACS URL, for example `https://na11.springcm.com/atlas/sso/SSOEndpoint.ashx`.


<a id="nestedblock--addons--sso_integration"></a>
### Nested Schema for `addons.sso_integration`

Optional:

- `name` (String) SSO integration name.
- `version` (String) SSO integration version installed.


<a id="nestedblock--addons--wams"></a>
### Nested Schema for `addons.wams`

Optional:

- `master_key` (String, Sensitive) Your master key for Windows Azure Mobile Services.


<a id="nestedblock--addons--wsfed"></a>
### Nested Schema for `addons.wsfed`


<a id="nestedblock--addons--zendesk"></a>
### Nested Schema for `addons.zendesk`

Optional:

- `account_name` (String) Zendesk account name. Usually the first segment in your Zendesk URL, for example `https://acme-org.zendesk.com` would be `acme-org`.


<a id="nestedblock--addons--zoom"></a>
### Nested Schema for `addons.zoom`

Optional:

- `account` (String) Zoom account name. Usually the first segment of your Zoom URL, for example `https://acme-org.zoom.us` would be `acme-org`.



<a id="nestedblock--anonymous_sessions"></a>
### Nested Schema for `anonymous_sessions`

Required:

- `active` (Boolean) If set to true, this client is allowed to create anonymous sessions. Requires `oidc_conformant` to be set to `true`. Set to `false` to disable. (EA only)


<a id="nestedblock--b2b_integration_configuration"></a>
### Nested Schema for `b2b_integration_configuration`

Optional:

- `integration_type` (String) The type of integration used to connect to this B2B integration client. One of custom_auth_server, third_party, application
- `sso_profiles` (List of String) ID of the self-service SSO profile (an `auth0_self_service_profile` id, in `ssp_...` format) linked to this B2B integration client. Maximum 1.


<a id="nestedblock--client_authentication_methods"></a>
### Nested Schema for `client_authentication_methods`

Required:

- `workload_federation` (Block List, Min: 1, Max: 1) Configuration for a Workload Federation client. A workload uses a token from a workload identity issuer to authenticate, and the rules decide which tokens Auth0 accepts. Auth0 accepts only a limited set of other properties for these clients. Contents can be updated in place but adding or removing whole block forces client recreation. (EA only) (see [below for nested schema](#nestedblock--client_authentication_methods--workload_federation))

<a id="nestedblock--client_authentication_methods--workload_federation"></a>
### Nested Schema for `client_authentication_methods.workload_federation`

Required:

- `issuer_id` (String) The ID of the workload identity issuer that the client trusts. Use the `id` of an `auth0_workload_identity_issuer` resource.
- `rules` (Block List, Min: 1, Max: 10) The rules that the claims of a workload token must match. A client has 1 to 10 rules. (see [below for nested schema](#nestedblock--client_authentication_methods--workload_federation--rules))

<a id="nestedblock--client_authentication_methods--workload_federation--rules"></a>
### Nested Schema for `client_authentication_methods.workload_federation.rules`

Required:

- `claim` (String) The claim to check. Use a `target_claim` of a mapping of the issuer.
- `pattern` (String) The value the claim must match. Use an exact value, or a prefix that ends in `*`.




<a id="nestedblock--default_organization"></a>
### Nested Schema for `default_organization`

Optional:

- `disable` (Boolean) If set, the `default_organization` will be removed.
- `flows` (List of String) Definition of the flow that needs to be configured. Eg. client_credentials
- `organization_id` (String) The unique identifier of the organization


<a id="nestedblock--express_configuration"></a>
### Nested Schema for `express_configuration`

Optional:

- `admin_login_domain` (String) The domain that admins are expected to log in via for authenticating for express configuration.
- `connection_profile_id` (String) The ID of the connection profile to use for this application.
- `enable_client` (Boolean) When true, all connections made via express configuration will be enabled for this application.
- `enable_organization` (Boolean) When true, all connections made via express configuration will have the associated organization enabled.
- `initiate_login_uri_template` (String) The URI users should bookmark to log in to this application. Variable substitution is permitted for: organization_name, organization_id, and connection_name.
- `linked_clients` (Block List) List of client IDs that are linked to this express configuration (e.g. web or mobile clients). (see [below for nested schema](#nestedblock--express_configuration--linked_clients))
- `okta_oin_client_id` (String) The unique identifier for the Okta OIN Express Configuration Client.
- `okta_oin_listing_url` (String) HTTPS URL of the application's listing in the Okta Integration Network (OIN) catalog.
- `user_attribute_profile_id` (String) The ID of the user attribute profile to use for this application.

Read-Only:

- `oin_submission_id` (String) The identifier of the published application in the OKTA OIN.

<a id="nestedblock--express_configuration--linked_clients"></a>
### Nested Schema for `express_configuration.linked_clients`

Optional:

- `client_id` (String) The ID of the linked client.



<a id="nestedblock--fedcm_login"></a>
### Nested Schema for `fedcm_login`

Required:

- `google` (Block List, Min: 1, Max: 1) Google FedCM configuration. (EA only) (see [below for nested schema](#nestedblock--fedcm_login--google))

<a id="nestedblock--fedcm_login--google"></a>
### Nested Schema for `fedcm_login.google`

Required:

- `is_enabled` (Boolean) Whether to show the Google FedCM prompt on Login. (EA only)



<a id="nestedblock--google_account_linking"></a>
### Nested Schema for `google_account_linking`

Required:

- `allow_streamlined_linking` (Boolean) Allow Google streamlined account linking for this client (EA only).


<a id="nestedblock--identity_assertion_authorization_grant"></a>
### Nested Schema for `identity_assertion_authorization_grant`

Required:

- `active` (Boolean) Whether the client can exchange ID-JAGs for access tokens. (EA only)


<a id="nestedblock--jwt_configuration"></a>
### Nested Schema for `jwt_configuration`

Optional:

- `alg` (String) Algorithm used to sign JWTs. Can be one of `HS256`, `RS256`, `PS256`.
- `lifetime_in_seconds` (Number) Number of seconds during which the JWT will be valid.
- `scopes` (Map of String) Permissions (scopes) included in JWTs.
- `secret_encoded` (Boolean) Indicates whether the client secret is Base64-encoded.


<a id="nestedblock--mobile"></a>
### Nested Schema for `mobile`

Optional:

- `android` (Block List, Max: 1) Configuration settings for Android native apps. (see [below for nested schema](#nestedblock--mobile--android))
- `ios` (Block List, Max: 1) Configuration settings for i0S native apps. (see [below for nested schema](#nestedblock--mobile--ios))

<a id="nestedblock--mobile--android"></a>
### Nested Schema for `mobile.android`

Optional:

- `app_package_name` (String)
- `sha256_cert_fingerprints` (List of String)


<a id="nestedblock--mobile--ios"></a>
### Nested Schema for `mobile.ios`

Optional:

- `app_bundle_identifier` (String)
- `team_id` (String)



<a id="nestedblock--my_organization_configuration"></a>
### Nested Schema for `my_organization_configuration`

Optional:

- `allowed_strategies` (List of String) The list of connection strategies that are allowed when creating organizations for this client (e.g. "okta", "samlp").
- `connection_deletion_behavior` (String) Controls the behavior when deleting connections associated with organizations for this client. Possible values: `allow`, `allow_if_empty`.
- `connection_profile_id` (String) The ID of the connection profile to use when creating organizations for this client.
- `enforce_permission_ceiling` (Boolean) When true, limits the permissions that organization admins can assign to members to only those held by the admin themselves. Requires the `my_org_member_management_ea` feature flag. Available in Early Access (EA).
- `enforce_self_assignment_restriction` (Boolean) When true, prevents organization admins from assigning permissions to themselves. Requires the `my_org_member_management_ea` feature flag. Available in Early Access (EA).
- `invitation_landing_client_id` (String) The client ID used as the invitation landing page when creating invitations through the My Organization API. Requires the tenant to have member management enabled, and the referenced client must allow organizations.
- `third_party_client_access` (Block List, Max: 1) Configures third-party client access to organizations created for this client through the My Organization API. Requires the `my_orgs_third_party_client_support` 	 (EA Only) (see [below for nested schema](#nestedblock--my_organization_configuration--third_party_client_access))
- `user_attribute_profile_id` (String) The ID of the user attribute profile to use when creating organizations for this client.

<a id="nestedblock--my_organization_configuration--third_party_client_access"></a>
### Nested Schema for `my_organization_configuration.third_party_client_access`

Required:

- `allowed_values` (List of String) The third-party client access values that can be set on organizations created for this client through the My Organization API. Required whenever this block is set — the API rejects the block without it. Possible values: `allow`, `block`. Unlike `auth0_connection_profile`'s `cross_app_access_resource_app`, a single value is accepted here. (EA Only)

Read-Only:

- `default_value` (String) The default third-party client access value applied to organizations created for this client. The API currently only accepts "block"; "allow" is rejected with a 400 error, so this is exposed as computed-only rather than user-settable. (EA Only)



<a id="nestedblock--native_social_login"></a>
### Nested Schema for `native_social_login`

Optional:

- `apple` (Block List, Max: 1) (see [below for nested schema](#nestedblock--native_social_login--apple))
- `facebook` (Block List, Max: 1) (see [below for nested schema](#nestedblock--native_social_login--facebook))
- `google` (Block List, Max: 1) (see [below for nested schema](#nestedblock--native_social_login--google))

<a id="nestedblock--native_social_login--apple"></a>
### Nested Schema for `native_social_login.apple`

Optional:

- `enabled` (Boolean)


<a id="nestedblock--native_social_login--facebook"></a>
### Nested Schema for `native_social_login.facebook`

Optional:

- `enabled` (Boolean)


<a id="nestedblock--native_social_login--google"></a>
### Nested Schema for `native_social_login.google`

Optional:

- `enabled` (Boolean)



<a id="nestedblock--oidc_logout"></a>
### Nested Schema for `oidc_logout`

Required:

- `backchannel_logout_urls` (Set of String) Set of URLs that are valid to call back from Auth0 for OIDC backchannel logout. Currently only one URL is allowed.

Optional:

- `backchannel_logout_initiators` (Block List, Max: 1) Configure OIDC logout initiators for the Client (see [below for nested schema](#nestedblock--oidc_logout--backchannel_logout_initiators))
- `backchannel_logout_session_metadata` (Block List, Max: 1) Controls whether session metadata is included in the logout token. Default value is null. (see [below for nested schema](#nestedblock--oidc_logout--backchannel_logout_session_metadata))

<a id="nestedblock--oidc_logout--backchannel_logout_initiators"></a>
### Nested Schema for `oidc_logout.backchannel_logout_initiators`

Required:

- `mode` (String) Determines the configuration method for enabling initiators. `custom` enables only the initiators listed in the backchannel_logout_selected_initiators set, `all` enables all current and future initiators.

Optional:

- `selected_initiators` (Set of String) Contains the list of initiators to be enabled for the given client.


<a id="nestedblock--oidc_logout--backchannel_logout_session_metadata"></a>
### Nested Schema for `oidc_logout.backchannel_logout_session_metadata`

Required:

- `include` (Boolean) The `include` property determines whether session metadata is included in the logout token.



<a id="nestedblock--oidc_support"></a>
### Nested Schema for `oidc_support`

Required:

- `is_allowed` (Boolean) Indicates whether the client may request optional OIDC scopes. When `false`, `allowed_scopes` and `allow_all_scopes` cannot be set.

Optional:

- `allow_all_scopes` (Boolean) Indicates whether the client may request all optional OIDC scopes. Conflicts with `allowed_scopes`.
- `allowed_scopes` (Set of String) Optional OIDC scopes the client may request. Possible values: [profile email address phone]. The `openid` scope is implied and must not be listed. Conflicts with `allow_all_scopes`.


<a id="nestedblock--refresh_token"></a>
### Nested Schema for `refresh_token`

Required:

- `expiration_type` (String) Options include `expiring`, `non-expiring`. Whether a refresh token will expire based on an absolute lifetime, after which the token can no longer be used. If rotation is `rotating`, this must be set to `expiring`.
- `rotation_type` (String) Options include `rotating`, `non-rotating`. When `rotating`, exchanging a refresh token will cause a new refresh token to be issued and the existing token will be invalidated. This allows for automatic detection of token reuse if the token is leaked.

Optional:

- `idle_token_lifetime` (Number) The time in seconds after which inactive refresh tokens will expire.
- `infinite_idle_token_lifetime` (Boolean) Whether inactive refresh tokens should remain valid indefinitely.
- `infinite_token_lifetime` (Boolean) Whether refresh tokens should remain valid indefinitely. If false, `token_lifetime` should also be set.
- `leeway` (Number) The amount of time in seconds in which a refresh token may be reused without triggering reuse detection.
- `policies` (Block Set) A collection of policies governing multi-resource refresh token exchange (MRRT), defining how refresh tokens can be used across different resource servers (see [below for nested schema](#nestedblock--refresh_token--policies))
- `token_lifetime` (Number) The absolute lifetime of a refresh token in seconds.

<a id="nestedblock--refresh_token--policies"></a>
### Nested Schema for `refresh_token.policies`

Required:

- `audience` (String) The identifier of the resource server to which the Multi Resource Refresh Token Policy applies
- `scope` (List of String) The resource server permissions granted under the Multi Resource Refresh Token Policy, defining the context in which an access token can be used



<a id="nestedblock--session_transfer"></a>
### Nested Schema for `session_transfer`

Optional:

- `allow_refresh_token` (Boolean) Indicates whether the application is allowed to use a refresh token when using a session_transfer_token session.
- `allowed_authentication_methods` (Set of String)
- `can_create_session_transfer_token` (Boolean) Indicates whether the application(Native app) can use the Token Exchange endpoint to create a session_transfer_token
- `delegation` (Block List, Max: 1) Configuration for delegation (impersonation) access using Session Transfer Tokens. (see [below for nested schema](#nestedblock--session_transfer--delegation))
- `enforce_cascade_revocation` (Boolean) Indicates whether revoking the parent Refresh Token that initiated a Native to Web flow and was used to issue a Session Transfer Token should trigger a cascade revocation affecting its dependent child entities. Usually configured in the native application.
- `enforce_device_binding` (String) Configures the level of device binding enforced when a session_transfer_token is consumed. Can be one of `ip`, `asn` or `none`.
- `enforce_online_refresh_tokens` (Boolean) Indicates whether Refresh Tokens created during a native-to-web session are tied to that session's lifetime. This determines if such refresh tokens should be automatically revoked when their corresponding sessions are. Usually configured in the web application.

<a id="nestedblock--session_transfer--delegation"></a>
### Nested Schema for `session_transfer.delegation`

Optional:

- `allow_delegated_access` (Boolean) Indicates whether delegation (impersonation) access is allowed using Session Transfer Tokens. Defaults to `false`.
- `enforce_device_binding` (String) Indicates the device binding enforcement for delegation (impersonation) access. If set to 'ip', device binding is enforced by IP. If set to 'asn', device binding is enforced by ASN. Defaults to `ip`.



<a id="nestedblock--token_exchange"></a>
### Nested Schema for `token_exchange`

Required:

- `allow_any_profile_of_type` (List of String) List of allowed profile types for token exchange. Supported values include: custom_authentication, on_behalf_of_token_exchange.


<a id="nestedblock--token_quota"></a>
### Nested Schema for `token_quota`

Required:

- `client_credentials` (Block List, Min: 1, Max: 1) The token quota configuration for client credentials. (see [below for nested schema](#nestedblock--token_quota--client_credentials))

<a id="nestedblock--token_quota--client_credentials"></a>
### Nested Schema for `token_quota.client_credentials`

Optional:

- `enforce` (Boolean) If enabled, the quota will be enforced and requests in excess of the quota will fail. If disabled, the quota will not be enforced, but notifications for requests exceeding the quota will be available in logs.
- `per_day` (Number) Maximum number of issued tokens per day
- `per_hour` (Number) Maximum number of issued tokens per hour

## Import

Import is supported using the following syntax:

```shell
# This resource can be imported by specifying the client ID.
#
# Example:
terraform import auth0_client.my_client "AaiyAPdpYdesoKnqjj8HJqRn4T5titww"
```
