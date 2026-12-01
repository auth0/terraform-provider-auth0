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
