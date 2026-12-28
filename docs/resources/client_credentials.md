---
page_title: "Resource: auth0_client_credentials"
description: |-
  With this resource, you can configure the method to use when making requests to any endpoint that requires this client to authenticate.
---

# Resource: auth0_client_credentials

With this resource, you can configure the method to use when making requests to any endpoint that requires this client to authenticate.

~> Do not use this resource for a client that has `client_authentication_methods` configured in the `auth0_client`
resource. Auth0 allows only one authentication method for each client, so this resource fails for such a client.

-> Refer to the [client secret rotation guide](https://registry.terraform.io/providers/auth0/auth0/latest/docs/guides/client_secret_rotation)
for instructions on how to rotate client secrets with zero downtime.

## Example Usage

```terraform
resource "auth0_client" "my_client" {
  name     = "Application - Acceptance Test"
  app_type = "non_interactive"

  jwt_configuration {
    alg = "RS256"
  }
}

# Configuring client_secret_post as an authentication method.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "client_secret_post"
}

# Configuring client_secret_basic as an authentication method.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "client_secret_basic"
}

# Configuring a write-only client secret.
# NOTE: Write-only arguments are supported in Terraform 1.11 and later.
# The secret is never stored in Terraform state. Increment
# client_secret_wo_version to rotate the secret.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method    = "client_secret_post"
  client_secret_wo         = "LUFqPx+sRLjbL7peYRPFmFu-bbvE7u7og4YUNe_C345=683341"
  client_secret_wo_version = 1
}

# Letting Auth0 generate a new client secret.
# The secret is rotated when the resource is created with this value set,
# and each time auto_client_secret_version changes.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method      = "client_secret_post"
  auto_client_secret_version = 1
}

# Configuring none as an authentication method.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "none"
}

# Configuring private_key_jwt as an authentication method.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "private_key_jwt"

  private_key_jwt {
    credentials {
      name                   = "Testing Credentials 1"
      credential_type        = "public_key"
      algorithm              = "RS256"
      parse_expiry_from_cert = true
      pem                    = <<EOF
-----BEGIN CERTIFICATE-----
MIIFWDCCA0ACCQDXqpBo3R...G9w0BAQsFADBuMQswCQYDVQQGEwJl
-----END CERTIFICATE-----
EOF
    }
  }
}

# Configuring tls_client_auth as an authentication method with a PEM certificate.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "tls_client_auth"

  tls_client_auth {
    credentials {
      name            = "Testing Credentials 1"
      credential_type = "cert_subject_dn"
      pem             = <<EOF
-----BEGIN CERTIFICATE-----
MIIFWDCCA0ACCQDXqpBo3R...G9w0BAQsFADBuMQswCQYDVQQGEwJl
-----END CERTIFICATE-----
EOF
    }
  }
}

# Configuring tls_client_auth as an authentication method with a subject_dn.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "tls_client_auth"

  tls_client_auth {
    credentials {
      name            = "Testing Credentials 1"
      credential_type = "cert_subject_dn"
      subject_dn      = "C=es\nST=Madrid\nL=Madrid\nO=Okta\nOU=DX-CDT\nCN=Developer Experience"
    }
  }
}

# Configuring self_signed_tls_client_auth as an authentication method.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "self_signed_tls_client_auth"

  self_signed_tls_client_auth {
    credentials {
      name            = "Testing Credentials 1"
      credential_type = "x509_cert"
      pem             = <<EOF
-----BEGIN CERTIFICATE-----
MIIFWDCCA0ACCQDXqpBo3R...G9w0BAQsFADBuMQswCQYDVQQGEwJl
-----END CERTIFICATE-----
EOF
    }
  }
}

# Configuring the client_secret.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  authentication_method = "client_secret_basic"
  client_secret         = "LUFqPx+sRLjbL7peYRPFmFu-bbvE7u7og4YUNe_C345=683341"
}

# Configuring token_vault_privileged_access.
# NOTE: This is an Early Access feature and requires the corresponding tenant
# entitlement. The credentials, ip_allowlist and grants blocks are always sent
# together, so all three are required.
resource "auth0_client_credentials" "test" {
  client_id = auth0_client.my_client.id

  token_vault_privileged_access {
    credentials {
      name            = "Token Vault Credentials 1"
      credential_type = "public_key"
      algorithm       = "RS256"
      pem             = <<EOF
-----BEGIN CERTIFICATE-----
MIIFWDCCA0ACCQDXqpBo3R...G9w0BAQsFADBuMQswCQYDVQQGEwJl
-----END CERTIFICATE-----
EOF
    }

    ip_allowlist = ["10.0.0.1", "192.168.1.0/24"]

    grants {
      connection = "google-oauth2"
      scopes     = ["https://www.googleapis.com/auth/calendar.readonly"]
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `client_id` (String) The ID of the client for which to configure the authentication method.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `authentication_method` (String) Configure the method to use when making requests to any endpoint that requires this client to authenticate. Options include `none` (public client without a client secret), `client_secret_post` (confidential client using HTTP POST parameters), `client_secret_basic` (confidential client using HTTP Basic), `private_key_jwt` (confidential client using a Private Key JWT), `tls_client_auth` (confidential client using CA-based mTLS authentication), `self_signed_tls_client_auth` (confidential client using mTLS authentication utilizing a self-signed certificate).
- `auto_client_secret_version` (Number) Version counter for rotating the client secret when using `client_secret_post` or `client_secret_basic` authentication method. Must be a positive integer (starting at `1`). The client secret is rotated when the resource is created with this value set, and each time this value changes. Conflicts with `client_secret`, `client_secret_wo`, `client_secret_wo_version`, `private_key_jwt`, `tls_client_auth` and `self_signed_tls_client_auth`.
- `client_secret` (String, Sensitive) Secret for the client when using `client_secret_post` or `client_secret_basic` authentication method. Keep this private. To access this attribute you need to add either `read:client_keys` or `read:client_credentials` scope to the Terraform client. Otherwise, the attribute will contain an empty string. The attribute will also be an empty string in case `private_key_jwt` is selected as an authentication method. **Note:** For better security, consider using `client_secret_wo` instead.
- `client_secret_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Secret for the client when using `client_secret_post` or `client_secret_basic` authentication method (write-only). This value is **not** stored in Terraform state. Bump `client_secret_wo_version` to rotate it. Requires Terraform 1.11+.
- `client_secret_wo_version` (Number) Version counter for `client_secret_wo`. Must be a positive integer (starting at `1`). Increment this value to trigger a client secret change when using `client_secret_wo`.
- `private_key_jwt` (Block List, Max: 1) Defines `private_key_jwt` client authentication method. (see [below for nested schema](#nestedblock--private_key_jwt))
- `self_signed_tls_client_auth` (Block List, Max: 1) Defines `tls_client_auth` client authentication method. (see [below for nested schema](#nestedblock--self_signed_tls_client_auth))
- `signed_request_object` (Block List, Max: 1) Configuration for JWT-secured Authorization Requests(JAR). (see [below for nested schema](#nestedblock--signed_request_object))
- `tls_client_auth` (Block List, Max: 1) Defines `tls_client_auth` client authentication method. (see [below for nested schema](#nestedblock--tls_client_auth))
- `token_vault_privileged_access` (Block List, Max: 1) Configures the client as a Token Vault privileged worker, allowing it to request Token Vault tokens on behalf of other users. This is an Early Access feature and must be enabled for your tenant. (see [below for nested schema](#nestedblock--token_vault_privileged_access))

### Read-Only

- `id` (String) The ID of this resource.

<a id="nestedblock--private_key_jwt"></a>
### Nested Schema for `private_key_jwt`

Required:

- `credentials` (Block Set, Min: 1, Max: 2) Client credentials available for use when Private Key JWT is in use as the client authentication method. A maximum of 2 client credentials can be set. (see [below for nested schema](#nestedblock--private_key_jwt--credentials))

<a id="nestedblock--private_key_jwt--credentials"></a>
### Nested Schema for `private_key_jwt.credentials`

Required:

- `credential_type` (String) Credential type. Supported types: `public_key`.
- `pem` (String) PEM-formatted public key (SPKI and PKCS1) or X509 certificate. Must be JSON escaped.

Optional:

- `algorithm` (String) Algorithm which will be used with the credential. Can be one of `RS256`, `RS384`, `PS256`. If not specified, `RS256` will be used.
- `expires_at` (String) The ISO 8601 formatted date representing the expiration of the credential. It is not possible to set this to never expire after it has been set. Recreate the certificate if needed.
- `name` (String) Friendly name for a credential.
- `parse_expiry_from_cert` (Boolean) Parse expiry from x509 certificate. If true, attempts to parse the expiry date from the provided PEM. If also the `expires_at` is set the credential expiry will be set to the explicit `expires_at` value.

Read-Only:

- `created_at` (String) The ISO 8601 formatted date the credential was created.
- `id` (String) The ID of the client credential.
- `key_id` (String) The key identifier of the credential, generated on creation.
- `updated_at` (String) The ISO 8601 formatted date the credential was updated.



<a id="nestedblock--self_signed_tls_client_auth"></a>
### Nested Schema for `self_signed_tls_client_auth`

Required:

- `credentials` (Block List, Min: 1) Credentials that will be enabled on the client for mTLS authentication utilizing self-signed certificates. (see [below for nested schema](#nestedblock--self_signed_tls_client_auth--credentials))

<a id="nestedblock--self_signed_tls_client_auth--credentials"></a>
### Nested Schema for `self_signed_tls_client_auth.credentials`

Required:

- `pem` (String) PEM-formatted X509 certificate. Must be JSON escaped.

Optional:

- `credential_type` (String) Credential type. Supported types: `x509_cert`.
- `name` (String) Friendly name for a credential.

Read-Only:

- `created_at` (String) The ISO 8601 formatted date the credential was created.
- `expires_at` (String) The ISO 8601 formatted date representing the expiration of the credential.
- `id` (String) The ID of the client credential.
- `thumbprint_sha256` (String) The X509 certificate's SHA256 thumbprint.
- `updated_at` (String) The ISO 8601 formatted date the credential was updated.



<a id="nestedblock--signed_request_object"></a>
### Nested Schema for `signed_request_object`

Required:

- `credentials` (Block List, Min: 1) Client credentials for use with JWT-secured authorization requests. (see [below for nested schema](#nestedblock--signed_request_object--credentials))

Optional:

- `required` (Boolean) Require JWT-secured authorization requests.

<a id="nestedblock--signed_request_object--credentials"></a>
### Nested Schema for `signed_request_object.credentials`

Required:

- `credential_type` (String) Credential type. Supported types: `public_key`.
- `pem` (String) PEM-formatted public key (SPKI and PKCS1) or X509 certificate. Must be JSON escaped.

Optional:

- `algorithm` (String) Algorithm which will be used with the credential. Can be one of `RS256`, `RS384`, `PS256`. If not specified, `RS256` will be used.
- `expires_at` (String) The ISO 8601 formatted date representing the expiration of the credential. It is not possible to set this to never expire after it has been set. Recreate the certificate if needed.
- `name` (String) Friendly name for a credential.
- `parse_expiry_from_cert` (Boolean) Parse expiry from x509 certificate. If true, attempts to parse the expiry date from the provided PEM. If also the `expires_at` is set the credential expiry will be set to the explicit `expires_at` value.

Read-Only:

- `created_at` (String) The ISO 8601 formatted date the credential was created.
- `id` (String) The ID of the client credential.
- `key_id` (String) The key identifier of the credential, generated on creation.
- `updated_at` (String) The ISO 8601 formatted date the credential was updated.



<a id="nestedblock--tls_client_auth"></a>
### Nested Schema for `tls_client_auth`

Required:

- `credentials` (Block List, Min: 1) Credentials that will be enabled on the client for CA-based mTLS authentication. (see [below for nested schema](#nestedblock--tls_client_auth--credentials))

<a id="nestedblock--tls_client_auth--credentials"></a>
### Nested Schema for `tls_client_auth.credentials`

Required:

- `credential_type` (String) Credential type. Supported types: `cert_subject_dn`.

Optional:

- `name` (String) Friendly name for a credential.
- `pem` (String) PEM-formatted X509 certificate. Must be JSON escaped. Mutually exlusive with `subject_dn` property.
- `subject_dn` (String) Subject Distinguished Name. Mutually exlusive with `pem` property.

Read-Only:

- `created_at` (String) The ISO 8601 formatted date the credential was created.
- `id` (String) The ID of the client credential.
- `updated_at` (String) The ISO 8601 formatted date the credential was updated.



<a id="nestedblock--token_vault_privileged_access"></a>
### Nested Schema for `token_vault_privileged_access`

Required:

- `credentials` (Block Set, Min: 1, Max: 2) Credentials the privileged worker may authenticate with. A maximum of 2 client credentials can be set. (see [below for nested schema](#nestedblock--token_vault_privileged_access--credentials))
- `ip_allowlist` (Set of String) Permitted IPv4 or IPv6 addresses, or CIDR ranges, from which the privileged worker may request tokens. A maximum of 10 entries can be set. Set to `[]` to clear the entries already configured.

Optional:

- `grants` (Block Set, Max: 5) Pins the connections, and the scopes within them, that the privileged worker may request tokens for. A maximum of 5 grants can be set, with a maximum of 20 scopes in total across all of them. Omit every `grants` block to clear the grants already configured. (see [below for nested schema](#nestedblock--token_vault_privileged_access--grants))

<a id="nestedblock--token_vault_privileged_access--credentials"></a>
### Nested Schema for `token_vault_privileged_access.credentials`

Required:

- `credential_type` (String) Credential type. Supported types: `public_key`.
- `pem` (String) PEM-formatted public key (SPKI and PKCS1) or X509 certificate. Must be JSON escaped.

Optional:

- `algorithm` (String) Algorithm which will be used with the credential. Can be one of `RS256`, `RS384`, `PS256`. If not specified, `RS256` will be used.
- `expires_at` (String) The ISO 8601 formatted date representing the expiration of the credential. It is not possible to set this to never expire after it has been set. Recreate the certificate if needed.
- `name` (String) Friendly name for a credential.
- `parse_expiry_from_cert` (Boolean) Parse expiry from x509 certificate. If true, attempts to parse the expiry date from the provided PEM. If also the `expires_at` is set the credential expiry will be set to the explicit `expires_at` value.

Read-Only:

- `created_at` (String) The ISO 8601 formatted date the credential was created.
- `id` (String) The ID of the client credential.
- `key_id` (String) The key identifier of the credential, generated on creation.
- `updated_at` (String) The ISO 8601 formatted date the credential was updated.


<a id="nestedblock--token_vault_privileged_access--grants"></a>
### Nested Schema for `token_vault_privileged_access.grants`

Required:

- `connection` (String) Name of the connection the grant applies to. The connection does not need to exist when the grant is configured; it is validated at runtime.
- `scopes` (Set of String) Scopes the privileged worker may request on the connection.

## Import

Import is supported using the following syntax:

```shell
# This resource can be imported by specifying the client ID.
#
# Example:
terraform import auth0_client_credentials.my_creds "AaiyAPdpYdesoKnqjj8HJqRn4T5titww"
```

~> Importing this resource when the `authentication_method` is set to `private_key_jwt` will force the resource to be recreated.
This is to be expected, because the pem file can't be checked for differences.
