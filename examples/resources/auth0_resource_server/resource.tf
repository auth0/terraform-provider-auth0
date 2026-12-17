resource "auth0_resource_server" "my_resource_server" {
  name        = "Example Resource Server (Managed by Terraform)"
  identifier  = "https://api.example.com"
  signing_alg = "RS256"

  allow_offline_access                            = true
  allow_online_access                             = true
  allow_online_access_with_ephemeral_sessions     = false
  require_consent_non_repudiation                 = true
  token_lifetime                                  = 8600
  skip_consent_for_verifiable_first_party_clients = true
  consent_policy                                  = "transactional-authorization-with-mfa"

  # Anonymous Sessions is an Early Access feature.
  token_lifetime_for_anonymous_access_tokens = 86400
  access_token {
    claims_mapping {
      custom_claims {
        name       = "country"
        expression = "anonymous_session.metadata.country"
      }
      custom_claims {
        name       = "city"
        expression = "anonymous_session.metadata.city"
      }
    }
  }

  token_encryption {
    format = "compact-nested-jwe"
    encryption_key {
      name      = "keyname"
      algorithm = "RSA-OAEP-256"
      pem       = <<EOF
-----BEGIN CERTIFICATE-----
MIIFWDCCA0ACCQDXqpBo3R...G9w0BAQsFADBuMQswCQYDVQQGEwJl
-----END CERTIFICATE-----
EOF
    }
  }
  authorization_details {
    type = "payment"
  }
  authorization_details {
    type = "non-payment"
  }
  proof_of_possession {
    mechanism = "mtls"
    required  = true
  }
  subject_type_authorization {
    user {
      policy = "allow_all"
    }
    client {
      policy = "require_client_grant"
    }
    # Anonymous Sessions is an Early Access feature.
    anonymous_user {
      policy = "require_client_grant"
    }
  }
}



# Sample OIN resource server configuration
resource "auth0_resource_server" "okta_oin_express_configuration_api" {
  identifier                                      = "urn:auth0:express-configure"
  name                                            = "Okta OIN Express Configuration API"
  signing_alg                                     = "RS256"
  signing_secret                                  = null
  skip_consent_for_verifiable_first_party_clients = false
  token_dialect                                   = null
  token_lifetime                                  = 86400
  verification_location                           = null
  proof_of_possession {
    disable   = true
    mechanism = null
    required  = false
  }
  token_encryption {
    disable = true
    format  = null
  }
}

# Default permissions for third-party applications, set via a client grant.
resource "auth0_client_grant" "default_3p_grant" {
  default_for = "third_party_clients"
  audience    = auth0_resource_server.my_resource_server.identifier
  scopes      = ["read:foo"]
}

# Universal Commerce Protocol (UCP) resource server (EA only).
# Only one typed resource server is allowed per tenant. To clear `type`, first remove the `dev.ucp` scopes,
# then remove the `type` attribute.
#
# resource "auth0_resource_server" "ucp" {
#   name       = "UCP Server"
#   identifier = "https://ucp.example.com/api"
#   type       = "universal_commerce_protocol_server"
# }
#
# resource "auth0_resource_server_scopes" "ucp_scopes" {
#   resource_server_identifier = auth0_resource_server.ucp.identifier
#
#   scopes {
#     name        = "dev.ucp.shopping.checkout"
#     description = "UCP checkout"
#   }
# }

# The My Organization API. Its name is fixed, and only the arguments that the API accepts for it can be set.
# Creating it also creates the Auth0-managed System Role `rol_sys_org_super_admin`. The role is not deleted
# with the resource server. (EA only)
data "auth0_tenant" "current" {}

resource "auth0_resource_server" "my_org" {
  identifier = "https://${data.auth0_tenant.current.domain}/my-org/"
}

# Read the System Role after the resource server exists.
data "auth0_role" "org_super_admin" {
  role_id    = "rol_sys_org_super_admin"
  depends_on = [auth0_resource_server.my_org]
}
