package resourceserver_test

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/auth0/go-auth0/management"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
	"github.com/auth0/terraform-provider-auth0/internal/auth0/resourceserver"
)

const testAccResourceServerConfigEmpty = `
resource "auth0_resource_server" "my_resource_server" {
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}
`

const testAccResourceServerConfigCreate = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = true
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	consent_policy                                  = "null"
	authorization_details {
		disable = true
	}
	token_encryption {
		disable = true
	}
	proof_of_possession {
		disable = true
	}
	subject_type_authorization {
		user {
		  policy = "allow_all"
		}
		client {
		  policy = "require_client_grant"
		}
  	}
}
`

const testAccResourceServerConfigUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false # <--- set to false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	consent_policy                                  = "transactional-authorization-with-mfa"
	authorization_details {
		type = "payment"
	}
	authorization_details {
		type = "not-payment"
	}
	token_encryption {
		format = "compact-nested-jwe"
		encryption_key {
			name      = "encryptkey"
			algorithm = "RSA-OAEP-256"
			pem       = <<EOF
%s
EOF
		}
	}
	proof_of_possession {
		mechanism = "mtls"
		required = true
	}
	subject_type_authorization {
		user {
		  policy = "deny_all"
		}
		client {
		  policy = "deny_all"
		}
  	}

}
`

const testAccResourceServerConfigWithDPoPUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false # <--- set to false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	consent_policy                                  = "transactional-authorization-with-mfa"
	authorization_details {
		type = "payment"
	}
	authorization_details {
		type = "not-payment"
	}
	token_encryption {
		format = "compact-nested-jwe"
		encryption_key {
			name      = "encryptkey"
			algorithm = "RSA-OAEP-256"
			pem       = <<EOF
%s
EOF
		}
	}
	proof_of_possession {
		mechanism = "dpop"
		required = true
		required_for = "all_clients"
	}

}
`

const testAccResourceServerInvalidAuthorizationDetails = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false # <--- set to false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	consent_policy                                  = "transactional-authorization-with-mfa"
	authorization_details {
		disable = true
		type    = "payment"
	}
	authorization_details {
		type = "not-payment"
	}

}
`

const testAccResourceServerInvalidTokenEncryption = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false # <--- set to false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	consent_policy                                  = "transactional-authorization-with-mfa"
	token_encryption {
		disable = true
		format  = "compact-nested-jwe"
		encryption_key {
			name      = "encryptkey"
			algorithm = "RSA-OAEP-256"
			pem       = <<EOF
%s
EOF
		}
	}

}
`

const testAccResourceServerInvalidProofOfPossession = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false # <--- set to false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	consent_policy                                  = "transactional-authorization-with-mfa"
	proof_of_possession {
		mechanism = "mtls"
		required = true
		disable  = true
	}

}
`

const testAccResourceServerConfigUpdateWithMissingAttributes = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false # <--- set to false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
}
`

const testAccResourceServerConfigUpdateWithAccessToken = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false
	token_dialect                                   = "access_token" # <--- set to access_token
}
`

const testAccResourceServerConfigUpdateWithAccessTokenAuthz = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = true # <--- set to true
	token_dialect                                   = "access_token_authz" # <--- set to access_token_authz
}
`

const testAccResourceServerConfigUpdateWithRFC9068Profile = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = false # <--- set to false
	token_dialect                                   = "rfc9068_profile" # <--- set to rfc9068_profile
}
`

const testAccResourceServerConfigUpdateWithRFC9068ProfileAuthz = `
resource "auth0_resource_server" "my_resource_server" {
	name                                            = "Acceptance Test - {{.testName}}"
	identifier                                      = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	signing_alg                                     = "RS256"
	allow_offline_access                            = false
	token_lifetime                                  = 7200
	token_lifetime_for_web                          = 3600
	skip_consent_for_verifiable_first_party_clients = true
	enforce_policies                                = true # <--- set to true
	token_dialect                                   = "rfc9068_profile_authz" # <--- set to rfc9068_profile_authz
}
`

const testAccResourceServerConfigEmptyAgain = `
resource "auth0_resource_server" "my_resource_server" {
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	name       = "Acceptance Test - {{.testName}}"
}
`

func TestAccResourceServer(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigEmpty, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", ""),
					resource.TestCheckResourceAttrSet("auth0_resource_server.my_resource_server", "signing_alg"),
					resource.TestCheckResourceAttrSet("auth0_resource_server.my_resource_server", "token_lifetime_for_web"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "consent_policy", "null"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.disable", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.disable", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.format", ""),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.#", "0"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.disable", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.mechanism", ""),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.required", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "subject_type_authorization.0.user.0.policy", "allow_all"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "subject_type_authorization.0.client.0.policy", "require_client_grant"),
				),
			},
			{
				Config:      acctest.ParseTestName(testAccResourceServerInvalidAuthorizationDetails, t.Name()),
				ExpectError: regexp.MustCompile(`only one of disable and type should be set in the authorization_details block`),
			},
			{
				Config:      fmt.Sprintf(acctest.ParseTestName(testAccResourceServerInvalidTokenEncryption, t.Name()), credsCert1),
				ExpectError: regexp.MustCompile(`only one of disable and format or encryption_key should be set in the token_encryption blocks`),
			},
			{
				Config:      acctest.ParseTestName(testAccResourceServerInvalidProofOfPossession, t.Name()),
				ExpectError: regexp.MustCompile(`only one of disable and mechanism or required should be set in the proof_of_possession block`),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccResourceServerConfigWithDPoPUpdate, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "consent_policy", "transactional-authorization-with-mfa"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.#", "2"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.type", "payment"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.1.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.1.type", "not-payment"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.format", "compact-nested-jwe"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.name", "encryptkey"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.algorithm", "RSA-OAEP-256"),
					resource.TestCheckResourceAttrSet("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.pem"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.mechanism", "dpop"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.required", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.required_for", "all_clients"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccResourceServerConfigUpdate, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "consent_policy", "transactional-authorization-with-mfa"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.#", "2"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.type", "payment"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.1.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.1.type", "not-payment"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.format", "compact-nested-jwe"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.name", "encryptkey"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.algorithm", "RSA-OAEP-256"),
					resource.TestCheckResourceAttrSet("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.pem"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.mechanism", "mtls"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.required", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "subject_type_authorization.0.user.0.policy", "deny_all"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "subject_type_authorization.0.client.0.policy", "deny_all"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigUpdateWithMissingAttributes, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "consent_policy", "transactional-authorization-with-mfa"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.#", "2"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.0.type", "payment"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.1.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "authorization_details.1.type", "not-payment"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.format", "compact-nested-jwe"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.name", "encryptkey"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.algorithm", "RSA-OAEP-256"),
					resource.TestCheckResourceAttrSet("auth0_resource_server.my_resource_server", "token_encryption.0.encryption_key.0.pem"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.disable", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.mechanism", "mtls"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "proof_of_possession.0.required", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigUpdateWithAccessToken, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_dialect", "access_token"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigUpdateWithAccessTokenAuthz, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_dialect", "access_token_authz"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigUpdateWithRFC9068Profile, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_dialect", "rfc9068_profile"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigUpdateWithRFC9068ProfileAuthz, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_dialect", "rfc9068_profile_authz"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerConfigEmptyAgain, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_web", "3600"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "skip_consent_for_verifiable_first_party_clients", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "enforce_policies", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_dialect", "rfc9068_profile_authz"),
				),
			},
		},
	})
}

const testAccAuth0ManagementAPIResourceImport = `
resource "auth0_resource_server" "auth0" {
	name                                            = "Auth0 Management API"
	identifier                                      = "https://terraform-provider-auth0-dev.eu.auth0.com/api/v2/"
	token_lifetime                                  = 86400
	skip_consent_for_verifiable_first_party_clients = false
}
`

func TestAccResourceServerAuth0APIManagementImport(t *testing.T) {
	if os.Getenv("AUTH0_DOMAIN") != acctest.RecordingsDomain {
		t.Skip()
	}

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:             testAccAuth0ManagementAPIResourceImport,
				ResourceName:       "auth0_resource_server.auth0",
				ImportState:        true,
				ImportStateId:      "xxxxxxxxxxxxxxxxxxxx",
				ImportStatePersist: true,
			},
			{
				Config: testAccAuth0ManagementAPIResourceImport,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "name", "Auth0 Management API"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "identifier", "https://terraform-provider-auth0-dev.eu.auth0.com/api/v2/"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "token_lifetime", "86400"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "skip_consent_for_verifiable_first_party_clients", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "allow_offline_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "token_lifetime_for_web", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.auth0", "scopes.#", "0"),
					resource.TestCheckNoResourceAttr("auth0_resource_server.auth0", "verification_location"),
					resource.TestCheckNoResourceAttr("auth0_resource_server.auth0", "enforce_policies"),
					resource.TestCheckNoResourceAttr("auth0_resource_server.auth0", "token_dialect"),
				),
			},
		},
	})
}

const testAccResourceServerACR = `
resource "auth0_resource_server" "my_account_api" {
	identifier     = "https://%s/me/"
	token_lifetime = %d
%s
}
`

const (
	testAccDefaultPolicyID = "019b76da-a800-73c9-b656-b349ae415c17"

	testAccAuthorizationPolicyEmpty = `
	authorization_policy {}
`

	testAccAuthorizationPolicySet = `
	authorization_policy {
		policy_id = "019b76da-a800-73c9-b656-b349ae415c17"
	}
`
)

func testAccResourceServerACRConfig(domain string, tokenLifetime int, policyBlock string) string {
	return fmt.Sprintf(testAccResourceServerACR, domain, tokenLifetime, policyBlock)
}

// TestAccResourceServer_ACR needs a tenant with the `acr` and `my_account_resource_server` flags.
func TestAccResourceServer_ACR(t *testing.T) {
	domain := os.Getenv("AUTH0_DOMAIN")
	const address = "auth0_resource_server.my_account_api"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccResourceServerACRConfig(domain, 600, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", "Auth0 My Account API"),
					resource.TestCheckResourceAttr(address, "identifier", fmt.Sprintf("https://%s/me/", domain)),
					resource.TestCheckResourceAttr(address, "authorization_policy.#", "1"),
					resource.TestCheckResourceAttr(address, "authorization_policy.0.policy_id", testAccDefaultPolicyID),
				),
			},
			{
				Config: testAccResourceServerACRConfig(domain, 700, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "token_lifetime", "700"),
					resource.TestCheckResourceAttr(address, "authorization_policy.#", "1"),
					resource.TestCheckResourceAttr(address, "authorization_policy.0.policy_id", testAccDefaultPolicyID),
				),
			},
			{
				Config: testAccResourceServerACRConfig(domain, 700, testAccAuthorizationPolicyEmpty),
				Check:  resource.TestCheckResourceAttr(address, "authorization_policy.#", "0"),
			},
			{
				Config: testAccResourceServerACRConfig(domain, 700, testAccAuthorizationPolicySet),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "authorization_policy.#", "1"),
					resource.TestCheckResourceAttr(address, "authorization_policy.0.policy_id", testAccDefaultPolicyID),
				),
			},
		},
	})
}

func TestAccResourceServer_ACREmptyBlockOnCreate(t *testing.T) {
	domain := os.Getenv("AUTH0_DOMAIN")

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccResourceServerACRConfig(domain, 600, testAccAuthorizationPolicyEmpty),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_account_api", "identifier", fmt.Sprintf("https://%s/me/", domain)),
					resource.TestCheckResourceAttr("auth0_resource_server.my_account_api", "authorization_policy.#", "0"),
				),
			},
		},
	})
}

const testAccResourceServerSystemAPIsCreate = `
resource "auth0_resource_server" "my_account" {
	name       = "Acceptance Test - My Account - {{.testName}}"
	identifier = "https://{{.domain}}/me/"
}

resource "auth0_resource_server" "my_org" {
	name       = "Acceptance Test - My Org - {{.testName}}"
	identifier = "https://{{.domain}}/my-org/"

	# Create sequentially so the recorded interactions replay deterministically.
	depends_on = [auth0_resource_server.my_account]
}
`

const testAccResourceServerSystemAPIsUpdate = `
resource "auth0_resource_server" "my_account" {
	name           = "Acceptance Test - My Account - {{.testName}}"
	identifier     = "https://{{.domain}}/me/"
	token_lifetime = 900
}

resource "auth0_resource_server" "my_org" {
	name           = "Acceptance Test - My Org - {{.testName}}"
	identifier     = "https://{{.domain}}/my-org/"
	token_lifetime = 900

	# Create sequentially so the recorded interactions replay deterministically.
	depends_on = [auth0_resource_server.my_account]
}
`

// TestAccResourceServerSystemAPIs verifies that the My Account and My
// Organization APIs can be activated and then updated. Both are system
// resource servers with a fixed name, so a different configured name must not
// produce a diff, and updates must not send the name to the API.
func TestAccResourceServerSystemAPIs(t *testing.T) {
	render := func(tpl string) string {
		return strings.NewReplacer(
			"{{.testName}}", t.Name(),
			"{{.domain}}", os.Getenv("AUTH0_DOMAIN"),
		).Replace(tpl)
	}

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: render(testAccResourceServerSystemAPIsCreate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_account", "name", "Auth0 My Account API"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_account", "is_system", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_org", "name", "Auth0 My Organization API"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_org", "is_system", "true"),
				),
			},
			{
				Config: render(testAccResourceServerSystemAPIsUpdate),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_account", "name", "Auth0 My Account API"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_account", "token_lifetime", "900"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_org", "name", "Auth0 My Organization API"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_org", "token_lifetime", "900"),
				),
			},
		},
	})
}

const testAccResourceServerOnlineAccessCreate = `
resource "auth0_resource_server" "my_resource_server" {
	name                                        = "Acceptance Test - {{.testName}}"
	identifier                                  = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	allow_online_access                         = true
	allow_online_access_with_ephemeral_sessions = true
}
`

const testAccResourceServerOnlineAccessUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name                                        = "Acceptance Test - {{.testName}}"
	identifier                                  = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	allow_online_access                         = false
	allow_online_access_with_ephemeral_sessions = false
}
`

func TestAccResourceServerOnlineAccess(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerOnlineAccessCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_online_access", "true"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_online_access_with_ephemeral_sessions", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerOnlineAccessUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_online_access", "false"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "allow_online_access_with_ephemeral_sessions", "false"),
				),
			},
		},
	})
}

const testAccResourceServerAnonymousUserCreate = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"

	token_lifetime_for_anonymous_access_tokens = 86400

	subject_type_authorization {
		anonymous_user {
			policy = "require_client_grant"
		}
	}
}
`

const testAccResourceServerAnonymousUserUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"

	token_lifetime_for_anonymous_access_tokens = 172800

	subject_type_authorization {
		anonymous_user {
			policy = "deny_all"
		}
	}
}
`

const testAccResourceServerAnonymousUserRemoved = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"

	subject_type_authorization {
		anonymous_user {
			policy = "deny_all"
		}
	}
}
`

func TestAccResourceServerAnonymousUser(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerAnonymousUserCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_anonymous_access_tokens", "86400"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "subject_type_authorization.0.anonymous_user.0.policy", "require_client_grant"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerAnonymousUserUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_anonymous_access_tokens", "172800"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "subject_type_authorization.0.anonymous_user.0.policy", "deny_all"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerAnonymousUserRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime_for_anonymous_access_tokens", "0"),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccResourceServerAnonymousUserRemoved, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

const testAccResourceServerAccessTokenCustomClaimsCreate = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"

	access_token {
		claims_mapping {
			custom_claims {
				name       = "country"
				expression = "anonymous_session.metadata.country"
			}
			custom_claims {
				name       = "region"
				expression = "anonymous_session.metadata.region"
			}
		}
	}
}
`

const testAccResourceServerAccessTokenCustomClaimsUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"

	access_token {
		claims_mapping {
			custom_claims {
				name       = "city"
				expression = "anonymous_session.metadata.city"
			}
		}
	}
}
`

const testAccResourceServerAccessTokenCustomClaimsCleared = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"

	access_token {
		claims_mapping {}
	}
}
`

const testAccResourceServerAccessTokenRemoved = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}
`

func TestAccResourceServerAccessTokenCustomClaims(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerAccessTokenCustomClaimsCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.#", "2"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.0.name", "country"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.0.expression", "anonymous_session.metadata.country"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.1.name", "region"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.1.expression", "anonymous_session.metadata.region"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerAccessTokenCustomClaimsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.#", "1"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.0.name", "city"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.0.expression", "anonymous_session.metadata.city"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerAccessTokenCustomClaimsCleared, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.0.claims_mapping.0.custom_claims.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerAccessTokenRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "access_token.#", "0"),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccResourceServerAccessTokenRemoved, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

const testAccResourceServerRequireConsentNonRepudiationCreate = `
resource "auth0_resource_server" "my_resource_server" {
	name                             = "Acceptance Test - {{.testName}}"
	identifier                       = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	require_consent_non_repudiation  = true
}
`

const testAccResourceServerRequireConsentNonRepudiationUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name                             = "Acceptance Test - {{.testName}}"
	identifier                       = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	require_consent_non_repudiation  = false
}
`

const testAccResourceServerRequireConsentNonRepudiationRemoved = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}
`

func TestAccResourceServerRequireConsentNonRepudiation(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerRequireConsentNonRepudiationCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "require_consent_non_repudiation", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerRequireConsentNonRepudiationUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "require_consent_non_repudiation", "false"),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccResourceServerRequireConsentNonRepudiationRemoved, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceServerTypeValidation(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: acctest.TestFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "auth0_resource_server" "my_resource_server" {
	identifier = "https://uat.api.terraform-provider-auth0.com/validation"
	type       = "universal_commerce_protocol"
}
`,
				ExpectError: regexp.MustCompile(`expected type to be one of \["universal_commerce_protocol_server"\]`),
			},
		},
	})
}

const testAccResourceServerUCPTypeCreate = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	type       = "universal_commerce_protocol_server"
}
`

const testAccResourceServerUCPTypeUpdate = `
resource "auth0_resource_server" "my_resource_server" {
	name           = "Acceptance Test - {{.testName}}"
	identifier     = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	token_lifetime = 7200
	type           = "universal_commerce_protocol_server"
}
`

const testAccResourceServerUCPTypeRemoved = `
resource "auth0_resource_server" "my_resource_server" {
	name           = "Acceptance Test - {{.testName}}"
	identifier     = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	token_lifetime = 7200
}
`

func TestAccResourceServerUCPType(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerUCPTypeCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "type", "universal_commerce_protocol_server"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerUCPTypeUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "token_lifetime", "7200"),
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "type", "universal_commerce_protocol_server"),
				),
			},
			{
				ResourceName:      "auth0_resource_server.my_resource_server",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerUCPTypeRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "type", ""),
				),
			},
		},
	})
}

const testAccResourceServerUCPTypeWithScopes = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
	type       = "universal_commerce_protocol_server"
}

resource "auth0_resource_server_scopes" "my_scopes" {
	resource_server_identifier = auth0_resource_server.my_resource_server.identifier

	scopes {
		name        = "dev.ucp.shopping.checkout"
		description = "UCP checkout"
	}
}
`

const testAccResourceServerUCPTypeWithScopesRemoved = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}
`

func TestAccResourceServerUCPTypeWithScopes(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccResourceServerUCPTypeWithScopes, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "type", "universal_commerce_protocol_server"),
					resource.TestCheckResourceAttr("auth0_resource_server_scopes.my_scopes", "scopes.#", "1"),
				),
			},
			{
				// Terraform does not order the scopes deletion against the type
				// clear, so the first apply may warn and leave the type set.
				Config: acctest.ParseTestName(testAccResourceServerUCPTypeWithScopesRemoved, t.Name()),
			},
			{
				Config: acctest.ParseTestName(testAccResourceServerUCPTypeWithScopesRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_resource_server.my_resource_server", "type", ""),
				),
			},
		},
	})
}

type fakeManagementError struct {
	status  int
	message string
}

func (e fakeManagementError) Status() int  { return e.status }
func (e fakeManagementError) Code() string { return "invalid_body" }
func (e fakeManagementError) Error() string {
	return fmt.Sprintf("%d: %s", e.status, e.message)
}

var _ management.Error = fakeManagementError{}

func TestIsUCPScopesReservedError(t *testing.T) {
	reserved := "Scopes with the 'dev.ucp' prefix are reserved for UCP servers"

	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{"reserved scopes", fakeManagementError{http.StatusBadRequest, reserved}, true},
		{"wrapped reserved scopes", fmt.Errorf("wrapped: %w", fakeManagementError{http.StatusBadRequest, reserved}), true},
		{"other 400", fakeManagementError{http.StatusBadRequest, "Payload validation error"}, false},
		{"reserved message with other status", fakeManagementError{http.StatusForbidden, reserved}, false},
		{"non management error", errors.New(reserved), false},
		{"nil", nil, false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			require.Equal(t, testCase.expected, resourceserver.IsUCPScopesReservedError(testCase.err))
		})
	}
}
