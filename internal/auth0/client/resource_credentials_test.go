package client_test

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const testAccDeletingTheResourceSetsTheTokenEndpointAuthMethodToADefaultOnTheClient = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}
`

const testAccThrowErrorWhenPrivateKeyJWTNoCredentials = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"
}
`

const testAccThrowErrorWhenPrivateKeyJWTWrongCredentialType = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "cert_subject_dn"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccCreateOneClientCredentialUsingPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccAddAnotherClientCredentialUsingPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
		credentials {
			name            = "Testing Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			parse_expiry_from_cert = false
			expires_at      = "2095-05-13T09:33:13.000Z"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccAddUpdateClientCredentialsPrivateKeyJWTExpiresAt = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
		credentials {
			name                   = "Testing Credentials 2"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = false
			expires_at             = "2096-05-13T09:33:13.000Z"
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccRemoveOneClientCredentialPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name            = "Testing Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			expires_at      = "2096-05-13T09:33:13.000Z"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccSwitchToClientSecretBasicFromPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_basic"
}
`

const testAccSwitchBackToUsePrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name            = "Testing Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			expires_at      = "2096-05-13T09:33:13.000Z"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

func TestAccClientAuthenticationMethodsPrivateKeyJWT(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	credsCert2, err := os.ReadFile("./../../../test/data/creds-cert-2.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenPrivateKeyJWTNoCredentials, t.Name()),
				ExpectError: regexp.MustCompile("Client Credentials Missing"),
			},
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenPrivateKeyJWTWrongCredentialType, t.Name()),
				ExpectError: regexp.MustCompile("expected .*credential_type to be one of .*public_key.* got cert_subject_dn"),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateOneClientCredentialUsingPrivateKeyJWT, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":                   "Testing Credentials 1",
						"credential_type":        "public_key",
						"algorithm":              "RS256",
						"parse_expiry_from_cert": "true",
						"expires_at":             "2033-05-13T09:33:13.000Z",
					}),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccAddAnotherClientCredentialUsingPrivateKeyJWT, t.Name()), credsCert1, credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":                   "Testing Credentials 1",
						"credential_type":        "public_key",
						"algorithm":              "RS256",
						"parse_expiry_from_cert": "true",
						"expires_at":             "2033-05-13T09:33:13.000Z",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":                   "Testing Credentials 2",
						"credential_type":        "public_key",
						"algorithm":              "RS256",
						"parse_expiry_from_cert": "false",
						"expires_at":             "2095-05-13T09:33:13.000Z",
					}),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccAddUpdateClientCredentialsPrivateKeyJWTExpiresAt, t.Name()), credsCert1, credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":                   "Testing Credentials 1",
						"credential_type":        "public_key",
						"algorithm":              "RS256",
						"parse_expiry_from_cert": "true",
						"expires_at":             "2033-05-13T09:33:13.000Z",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":                   "Testing Credentials 2",
						"credential_type":        "public_key",
						"algorithm":              "RS256",
						"parse_expiry_from_cert": "false",
						"expires_at":             "2096-05-13T09:33:13.000Z",
					}),
				),
			},
			{
				Config:            fmt.Sprintf(acctest.ParseTestName(testAccAddUpdateClientCredentialsPrivateKeyJWTExpiresAt, t.Name()), credsCert1, credsCert2),
				ResourceName:      "auth0_client_credentials.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"private_key_jwt.0.credentials",
				},
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccRemoveOneClientCredentialPrivateKeyJWT, t.Name()), credsCert2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":            "Testing Credentials 2",
						"credential_type": "public_key",
						"algorithm":       "RS256",
						"expires_at":      "2096-05-13T09:33:13.000Z",
					}),
				),
			},
			{
				Config: acctest.ParseTestName(testAccSwitchToClientSecretBasicFromPrivateKeyJWT, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_basic"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "0"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccSwitchBackToUsePrivateKeyJWT, t.Name()), credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name":            "Testing Credentials 2",
						"credential_type": "public_key",
						"algorithm":       "RS256",
						"expires_at":      "2096-05-13T09:33:13.000Z",
					}),
				),
			},
			{
				Config: acctest.ParseTestName(testAccDeletingTheResourceSetsTheTokenEndpointAuthMethodToADefaultOnTheClient, t.Name()),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
				),
			},
		},
	})
}

const testAccCreateTwoClientCredentialsUsingPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
		credentials {
			name                   = "Testing Credentials 2"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccReplaceBothClientCredentialsUsingPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Testing Credentials 3"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
		credentials {
			name                   = "Testing Credentials 4"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

func TestAccClientCredentialsPrivateKeyJWTFullRotation(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	credsCert2, err := os.ReadFile("./../../../test/data/creds-cert-2.pem")
	require.NoError(t, err)

	credsCert3, err := os.ReadFile("./../../../test/data/creds-cert-3.pem")
	require.NoError(t, err)

	credsCert4, err := os.ReadFile("./../../../test/data/creds-cert-4.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateTwoClientCredentialsUsingPrivateKeyJWT, t.Name()), credsCert1, credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name": "Testing Credentials 1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name": "Testing Credentials 2",
					}),
				),
			},
			{
				// Replace both credentials in a single apply.
				Config: fmt.Sprintf(acctest.ParseTestName(testAccReplaceBothClientCredentialsUsingPrivateKeyJWT, t.Name()), credsCert3, credsCert4),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name": "Testing Credentials 3",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name": "Testing Credentials 4",
					}),
				),
			},
		},
	})
}

const testAccCreateCredentialForRenameSameKeyRegression = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Credential A"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = false
			expires_at             = "2096-05-13T09:33:13.000Z"
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccRenameCredentialSameKeyRegression = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name                   = "Credential B"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = false
			expires_at             = "2096-05-13T09:33:13.000Z"
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

// findCredentialSetAttr locates the sole "private_key_jwt.0.credentials.<hash>.<attr>"
// entry for a TypeSet with exactly one credential and returns its value. The hash
// segment isn't predictable across applies, so callers can't address it by index.
func findCredentialSetAttr(s *terraform.State, resourceName, attr string) (string, error) {
	rs, ok := s.RootModule().Resources[resourceName]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", resourceName)
	}

	prefix := "private_key_jwt.0.credentials."
	suffix := "." + attr
	for key, value := range rs.Primary.Attributes {
		if strings.HasPrefix(key, prefix) && strings.HasSuffix(key, suffix) {
			return value, nil
		}
	}

	return "", fmt.Errorf("no %s.*%s attribute found on %s", prefix, suffix, resourceName)
}

// TestAccClientCredentialsPrivateKeyJWTRenameWithSameKeyRotates is the regression
// test for TFP-ESD-65375: renaming a private_key_jwt credential while keeping its
// PEM identical must surface as a real plan change and a real detach+create
// rotation against the live API, not be paired away into an empty diff by
// classifyCredentialChanges. It also covers the single-credential slot/pool
// collision this rotation exercises: with only one of two attached slots and one
// of four pool slots used, the planner has headroom to add before removing, so
// without planCredentialRotation's same-key collision guard this would 400 with
// "credentials contains public keys that already exist in client" instead of
// rotating cleanly.
func TestAccClientCredentialsPrivateKeyJWTRenameWithSameKeyRotates(t *testing.T) {
	credsCert, err := os.ReadFile("./../../../test/data/creds-cert-2.pem")
	require.NoError(t, err)

	var originalCredentialID, originalKeyID string

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateCredentialForRenameSameKeyRegression, t.Name()), credsCert),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name": "Credential A",
					}),
					func(s *terraform.State) error {
						id, err := findCredentialSetAttr(s, "auth0_client_credentials.test", "id")
						if err != nil {
							return err
						}
						originalCredentialID = id

						keyID, err := findCredentialSetAttr(s, "auth0_client_credentials.test", "key_id")
						if err != nil {
							return err
						}
						originalKeyID = keyID

						return nil
					},
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccRenameCredentialSameKeyRegression, t.Name()), credsCert),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "private_key_jwt.0.credentials.*", map[string]string{
						"name": "Credential B",
					}),
					func(s *terraform.State) error {
						id, err := findCredentialSetAttr(s, "auth0_client_credentials.test", "id")
						if err != nil {
							return err
						}
						if id == originalCredentialID {
							return fmt.Errorf("expected the rename to detach the old credential and attach a new one, got the same credential ID %q as before the rename", id)
						}

						keyID, err := findCredentialSetAttr(s, "auth0_client_credentials.test", "key_id")
						if err != nil {
							return err
						}
						if keyID != originalKeyID {
							return fmt.Errorf("expected the rotated credential to carry the same public key (key_id %q), got %q", originalKeyID, keyID)
						}

						return nil
					},
				),
			},
			{
				// Confirms the rotation converged: re-applying the same config
				// produces no further plan changes.
				Config:   fmt.Sprintf(acctest.ParseTestName(testAccRenameCredentialSameKeyRegression, t.Name()), credsCert),
				PlanOnly: true,
			},
		},
	})
}

const testAccThrowErrorWhenTLSClientAuthNoCredentials = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "tls_client_auth"
}
`

const testAccThrowErrorWhenTLSClientAuthWrongCredentialType = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "tls_client_auth"

	tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "public_key"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccThrowErrorWhenTLSClientAuthPEMSubjectDN = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "tls_client_auth"

	tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "cert_subject_dn"
			subject_dn      = "C=es\nST=Madrid\nL=Madrid\nO=Okta\nOU=DX-CDT\nCN=Developer Experience"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccCreateClientCredentialUsingTLSClientAuthPEM = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "tls_client_auth"

	tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "cert_subject_dn"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccCreateClientCredentialUsingTLSClientAuthSubjectDN = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "tls_client_auth"

	tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "cert_subject_dn"
			subject_dn      = "C=es\nST=Madrid\nL=Madrid\nO=Okta\nOU=DX-CDT\nCN=Developer Experience"
		}
	}
}
`

const testAccSwitchToClientSecretBasicFromTLSClientAuth = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_basic"
}
`

const testAccSwitchBackToUseTLSClientAuthSubjectDN = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "tls_client_auth"

	tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "cert_subject_dn"
			subject_dn      = "C=es\nST=Madrid\nL=Madrid\nO=Okta\nOU=DX-CDT\nCN=Developer Experience"
		}
	}
}
`

func TestAccClientAuthenticationMethodsTLSClientAuth(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenTLSClientAuthNoCredentials, t.Name()),
				ExpectError: regexp.MustCompile("Client Credentials Missing"),
			},
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenTLSClientAuthWrongCredentialType, t.Name()),
				ExpectError: regexp.MustCompile("expected .*credential_type to be one of .*cert_subject_dn.* got public_key"),
			},
			{
				Config:      fmt.Sprintf(acctest.ParseTestName(testAccThrowErrorWhenTLSClientAuthPEMSubjectDN, t.Name()), credsCert1),
				ExpectError: regexp.MustCompile("Client Credentials Invalid"),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateClientCredentialUsingTLSClientAuthPEM, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "tls_client_auth"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.credential_type", "cert_subject_dn"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.subject_dn"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.updated_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccCreateClientCredentialUsingTLSClientAuthSubjectDN, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "tls_client_auth"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.credential_type", "cert_subject_dn"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.subject_dn"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.updated_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccSwitchToClientSecretBasicFromTLSClientAuth, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_basic"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccSwitchBackToUseTLSClientAuthSubjectDN, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "tls_client_auth"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.credential_type", "cert_subject_dn"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.subject_dn"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "tls_client_auth.0.credentials.0.updated_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccDeletingTheResourceSetsTheTokenEndpointAuthMethodToADefaultOnTheClient, t.Name()),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
				),
			},
		},
	})
}

const testAccThrowErrorWhenSelfSignedTLSClientAuthNoCredentials = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "self_signed_tls_client_auth"
}
`

const testAccThrowErrorWhenSelfSignedTLSClientAuthWrongCredentialType = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	authentication_method = "self_signed_tls_client_auth"

	self_signed_tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "public_key"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccCreateClientCredentialUsingSelfSignedTLSClientAuth = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "self_signed_tls_client_auth"

	self_signed_tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "x509_cert"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccSwitchToClientSecretBasicFromSelfSignedTLSClientAuth = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_basic"
}
`

const testAccSwitchBackToUseSelfSignedTLSClientAuth = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "self_signed_tls_client_auth"

	self_signed_tls_client_auth {
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "x509_cert"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

func TestAccClientAuthenticationMethodsSelfSignedTLSClientAuth(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenSelfSignedTLSClientAuthNoCredentials, t.Name()),
				ExpectError: regexp.MustCompile("Client Credentials Missing"),
			},
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenSelfSignedTLSClientAuthWrongCredentialType, t.Name()),
				ExpectError: regexp.MustCompile("expected .*credential_type to be one of .*x509_cert.* got public_key"),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateClientCredentialUsingSelfSignedTLSClientAuth, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "self_signed_tls_client_auth"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.credential_type", "x509_cert"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.updated_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.expires_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccSwitchToClientSecretBasicFromSelfSignedTLSClientAuth, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_basic"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "0"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccSwitchBackToUseSelfSignedTLSClientAuth, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "self_signed_tls_client_auth"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.credential_type", "x509_cert"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.updated_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "self_signed_tls_client_auth.0.credentials.0.expires_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccDeletingTheResourceSetsTheTokenEndpointAuthMethodToADefaultOnTheClient, t.Name()),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
				),
			},
		},
	})
}

const testAccAllowUpdatingTheClientSecret = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials With Secret Rotation"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"
	client_secret         = "LUFqPx+sRLjbL7peYRPFmFu-bbvE7u7og4YUNe_C345=683341"
}
`

func TestAccAllowUpdatingTheClientSecret(t *testing.T) {
	// When run with recorded HTTP requests, the http recorder
	// redacts the client secret. If this test needs to be updated,
	// a few of the redacted client secrets in the recording should
	// be replaced with the one in the test instead of [REDACTED].
	// This currently occurs in interactions 5, 6, 7, and 10, but
	// the numbers may change with as the code changes.

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccAllowUpdatingTheClientSecret,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", "Acceptance Test - Client Credentials With Secret Rotation"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_post"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret", "LUFqPx+sRLjbL7peYRPFmFu-bbvE7u7og4YUNe_C345=683341"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "0"),
				),
			},
		},
	})
}

const testAccClientSecretWriteOnlyVersion1 = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials Write-Only - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test" {
	client_id                = auth0_client.my_client.id
	authentication_method    = "client_secret_post"
	client_secret_wo         = "wo-secret-value-v1-683341-LUFqPx+sRLjbL7peYRPFmFu-bbvE7u7og4YUNe_C345="
	client_secret_wo_version = 1
}
`

const testAccClientSecretWriteOnlyVersion2 = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials Write-Only - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test" {
	client_id                = auth0_client.my_client.id
	authentication_method    = "client_secret_post"
	client_secret_wo         = "wo-secret-value-v2-998877-LUFqPx+sRLjbL7peYRPFmFu-bbvE7u7og4YUNe_C345="
	client_secret_wo_version = 2
}
`

func TestAccClientCredentialsWriteOnlySecret(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientSecretWriteOnlyVersion1, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_post"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret_wo_version", "1"),
					resource.TestCheckNoResourceAttr("auth0_client_credentials.test", "client_secret_wo"),
					resource.TestCheckNoResourceAttr("auth0_client_credentials.test", "client_secret"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSecretWriteOnlyVersion2, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "client_secret_wo_version", "2"),
					resource.TestCheckNoResourceAttr("auth0_client_credentials.test", "client_secret_wo"),
					resource.TestCheckNoResourceAttr("auth0_client_credentials.test", "client_secret"),
				),
			},
		},
	})
}

const testAccClientCredentialsAutoSecretVersion1 = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials Auto Secret - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test" {
	client_id                  = auth0_client.my_client.id
	authentication_method      = "client_secret_post"
	auto_client_secret_version = 1
}
`

const testAccClientCredentialsAutoSecretVersion2 = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials Auto Secret - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test" {
	client_id                  = auth0_client.my_client.id
	authentication_method      = "client_secret_post"
	auto_client_secret_version = 2
}
`

const testAccClientCredentialsAutoSecretVersionRemoved = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials Auto Secret - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"
}
`

// The recording limits the rotate-secret requests: a step may replay only the
// POST requests that were recorded, so the step that removes the version cannot
// send one. A missing POST does not fail the test, because go-vcr does not
// require every recorded request to be used. The recorder redacts the secret,
// so the values cannot be compared between steps.
func TestAccClientCredentialsAutoSecretRotation(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientCredentialsAutoSecretVersion1, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_post"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "auto_client_secret_version", "1"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientCredentialsAutoSecretVersion2, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "auto_client_secret_version", "2"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientCredentialsAutoSecretVersionRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "auto_client_secret_version", "0"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
				),
			},
		},
	})
}

const testAccThrowErrorWhenSignedRequestObjectNoCredentials = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id
	signed_request_object {
		required = true
	}
}
`

const testAccThrowErrorWhenSignedRequestObjectWrongCredentialType = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "my_client_credentials" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		required = true
		credentials {
			name            = "Testing Credentials 1"
			credential_type = "cert_subject_dn"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccCreateOneClientCredentialUsingSignedRequestObject = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		required = false
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccChangeRequiredClientCredentialUsingSignedRequestObject = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		required = true
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccAddAnotherClientCredentialUsingSignedRequestObject = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		required = true
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			pem                    = <<EOF
%s
EOF
		}
		credentials {
			name            = "Testing Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			parse_expiry_from_cert = false
			expires_at      = "2095-05-13T09:33:13.000Z"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccAddUpdateClientCredentialsSignedRequestObjectExpiresAt = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		required = true
		credentials {
			name                   = "Testing Credentials 1"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = true
			expires_at             = "2050-05-13T09:33:13.000Z" # This takes precedence.
			pem                    = <<EOF
%s
EOF
		}
		credentials {
			name                   = "Testing Credentials 2"
			credential_type        = "public_key"
			algorithm              = "RS256"
			parse_expiry_from_cert = false
			expires_at             = "2095-05-13T09:33:13.000Z"
			pem                    = <<EOF
%s
EOF
		}
	}
}
`

const testAccRemoveOneClientCredentialSignedRequestObject = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		required = true
		credentials {
			name            = "Testing Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			expires_at      = "2095-05-13T09:33:13.000Z"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

const testAccSwitchToClientSecretBasicFromSignedRequestObject = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_basic"
}
`

const testAccSwitchBackToUseSignedRequestObject = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id

	signed_request_object {
		credentials {
			name            = "Testing Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			expires_at      = "2095-05-13T09:33:13.000Z"
			pem             = <<EOF
%s
EOF
		}
	}
}
`

func TestAccClientAuthenticationMethodsSignedRequestObject(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	credsCert2, err := os.ReadFile("./../../../test/data/creds-cert-2.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenSignedRequestObjectNoCredentials, t.Name()),
				ExpectError: regexp.MustCompile("Insufficient credentials blocks"),
			},
			{
				Config:      acctest.ParseTestName(testAccThrowErrorWhenSignedRequestObjectWrongCredentialType, t.Name()),
				ExpectError: regexp.MustCompile("expected signed_request_object.0.credentials.0.credential_type to be one of .*public_key.* got cert_subject_dn"),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateOneClientCredentialUsingSignedRequestObject, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.required", "false"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.parse_expiry_from_cert", "true"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.expires_at", "2033-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.updated_at"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccChangeRequiredClientCredentialUsingSignedRequestObject, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.required", "true"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.parse_expiry_from_cert", "true"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.expires_at", "2033-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.updated_at"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccAddAnotherClientCredentialUsingSignedRequestObject, t.Name()), credsCert1, credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.#", "2"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.parse_expiry_from_cert", "true"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.expires_at", "2033-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.updated_at"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.name", "Testing Credentials 2"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.parse_expiry_from_cert", "false"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.expires_at", "2095-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.updated_at"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccAddUpdateClientCredentialsSignedRequestObjectExpiresAt, t.Name()), credsCert1, credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.#", "2"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.name", "Testing Credentials 1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.parse_expiry_from_cert", "true"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.expires_at", "2050-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.updated_at"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.name", "Testing Credentials 2"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.parse_expiry_from_cert", "false"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.1.expires_at", "2095-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.1.updated_at"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccRemoveOneClientCredentialSignedRequestObject, t.Name()), credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.name", "Testing Credentials 2"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.parse_expiry_from_cert", "false"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.expires_at", "2095-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.updated_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccSwitchToClientSecretBasicFromSignedRequestObject, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_basic"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "tls_client_auth.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "self_signed_tls_client_auth.#", "0"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccSwitchBackToUseSignedRequestObject, t.Name()), credsCert2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.name", "Testing Credentials 2"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.credential_type", "public_key"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.algorithm", "RS256"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.parse_expiry_from_cert", "false"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "signed_request_object.0.credentials.0.expires_at", "2095-05-13T09:33:13.000Z"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.pem"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.key_id"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.created_at"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "signed_request_object.0.credentials.0.updated_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccDeletingTheResourceSetsTheTokenEndpointAuthMethodToADefaultOnTheClient, t.Name()),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
				),
			},
		},
	})
}

const testAccThrowErrorWhenTokenVaultPrivilegedAccessInvalidIP = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 1"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = ["not-an-ip"]

		grants {
			connection = "google-oauth2"
			scopes     = ["https://www.googleapis.com/auth/calendar.readonly"]
		}
	}
}
`

const testAccCreateTokenVaultPrivilegedAccess = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 1"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = ["10.0.0.1"]

		grants {
			connection = "google-oauth2"
			scopes     = ["https://www.googleapis.com/auth/calendar.readonly"]
		}
	}
}
`

const testAccUpdateTokenVaultPrivilegedAccessAllowlistAndGrantsOnly = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 1"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = ["10.0.0.1", "192.168.1.0/24"]

		grants {
			connection = "google-oauth2"
			scopes = [
				"https://www.googleapis.com/auth/calendar.readonly",
				"https://www.googleapis.com/auth/calendar.events",
			]
		}

		grants {
			connection = "github"
			scopes     = ["repo"]
		}
	}
}
`

const testAccRotateTokenVaultPrivilegedAccessCredential = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = ["10.0.0.1", "192.168.1.0/24"]

		grants {
			connection = "google-oauth2"
			scopes = [
				"https://www.googleapis.com/auth/calendar.readonly",
				"https://www.googleapis.com/auth/calendar.events",
			]
		}

		grants {
			connection = "github"
			scopes     = ["repo"]
		}
	}
}
`

// Zero grants blocks and an empty ip_allowlist. Both are the documented way to
// clear those fields without tearing the worker down, so both must stay
// expressible: grants is Optional precisely so MinItems: 1 is not synthesized.
const testAccClearTokenVaultPrivilegedAccessAllowlistAndGrants = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 2"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = []
	}
}
`

const testAccRemoveTokenVaultPrivilegedAccess = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"
}
`

const testAccTokenVaultPrivilegedAccessWithPrivateKeyJWT = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			name            = "PKJWT Credentials"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}
	}

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 1"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = ["10.0.0.1"]

		grants {
			connection = "google-oauth2"
			scopes     = ["https://www.googleapis.com/auth/calendar.readonly"]
		}
	}
}
`

const testAccTokenVaultPrivilegedAccessAfterAuthMethodSwitch = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Client Credentials - {{.testName}}"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test" {
	client_id             = auth0_client.my_client.id
	authentication_method = "client_secret_post"

	token_vault_privileged_access {
		credentials {
			name            = "Token Vault Credentials 1"
			credential_type = "public_key"
			algorithm       = "RS256"
			pem             = <<EOF
%s
EOF
		}

		ip_allowlist = ["10.0.0.1"]

		grants {
			connection = "google-oauth2"
			scopes     = ["https://www.googleapis.com/auth/calendar.readonly"]
		}
	}
}
`

// TestAccClientCredentialsTokenVaultPrivilegedAccessSurvivesAuthMethodSwitch covers
// switching authentication_method away from private_key_jwt while the Token Vault
// block stays in the configuration.
//
// The detach that precedes the switch-away deletion clears only the authentication
// method and signed_request_object, so the worker's credential is still attached
// when that deletion runs. Deleting it there fails with "Cannot delete credential
// still associated with a client", aborting the update after the detach has already
// landed. Like the test above, this is Early Access.
func TestAccClientCredentialsTokenVaultPrivilegedAccessSurvivesAuthMethodSwitch(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	credsCert2, err := os.ReadFile("./../../../test/data/creds-cert-2.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(
					acctest.ParseTestName(testAccTokenVaultPrivilegedAccessWithPrivateKeyJWT, t.Name()),
					credsCert1, credsCert2,
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
				),
			},
			{
				// The authentication method's credential is released by the detach and
				// deleted; the worker's credential is not, and must be left alone.
				Config: fmt.Sprintf(
					acctest.ParseTestName(testAccTokenVaultPrivilegedAccessAfterAuthMethodSwitch, t.Name()),
					credsCert2,
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "authentication_method", "client_secret_post"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "private_key_jwt.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.*", map[string]string{
						"name": "Token Vault Credentials 1",
					}),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.ip_allowlist.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.#", "1"),
				),
			},
		},
	})
}

// TestAccClientCredentialsTokenVaultPrivilegedAccess covers token_vault_privileged_access,
// which is Early Access: running it live needs a tenant entitled to the feature and the
// create: and update:client_token_vault_privileged_access scopes on the client grant.
// Replaying the recorded cassette needs neither.
func TestAccClientCredentialsTokenVaultPrivilegedAccess(t *testing.T) {
	credsCert1, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	credsCert2, err := os.ReadFile("./../../../test/data/creds-cert-2.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      fmt.Sprintf(acctest.ParseTestName(testAccThrowErrorWhenTokenVaultPrivilegedAccessInvalidIP, t.Name()), credsCert1),
				ExpectError: regexp.MustCompile("expected .* to be a valid IPv4/IPv6 address or CIDR range"),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateTokenVaultPrivilegedAccess, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.*", map[string]string{
						"name":            "Token Vault Credentials 1",
						"credential_type": "public_key",
						"algorithm":       "RS256",
					}),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.ip_allowlist.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.ip_allowlist.*", "10.0.0.1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.*", map[string]string{
						"connection": "google-oauth2",
						"scopes.#":   "1",
					}),
				),
			},
			{
				// Only ip_allowlist and grants change. The credential stays put, but the
				// whole object still has to go out because the API rejects a partial one.
				Config: fmt.Sprintf(acctest.ParseTestName(testAccUpdateTokenVaultPrivilegedAccessAllowlistAndGrantsOnly, t.Name()), credsCert1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.*", map[string]string{
						"name": "Token Vault Credentials 1",
					}),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.ip_allowlist.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.ip_allowlist.*", "192.168.1.0/24"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.*", map[string]string{
						"connection": "github",
						"scopes.#":   "1",
					}),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.*", map[string]string{
						"connection": "google-oauth2",
						"scopes.#":   "2",
					}),
				),
			},
			{
				// Rotate the credential. The planner has to keep every intermediate
				// state valid without exceeding the 4-credential pool.
				Config: fmt.Sprintf(acctest.ParseTestName(testAccRotateTokenVaultPrivilegedAccessCredential, t.Name()), credsCert2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.*", map[string]string{
						"name": "Token Vault Credentials 2",
					}),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.0.key_id"),
				),
			},
			{
				Config: fmt.Sprintf(acctest.ParseTestName(testAccClearTokenVaultPrivilegedAccessAllowlistAndGrants, t.Name()), credsCert2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.ip_allowlist.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.grants.#", "0"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
				),
			},
			{
				// Dropping the block sends token_vault_privileged_access: null and then
				// deletes the credentials this resource created for it.
				Config: acctest.ParseTestName(testAccRemoveTokenVaultPrivilegedAccess, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.#", "0"),
				),
			},
			{
				// Recreate it so the destroy path exercises the removal PATCH; without
				// that, deleting the still-attached credential would fail.
				Config: fmt.Sprintf(acctest.ParseTestName(testAccCreateTokenVaultPrivilegedAccess, t.Name()), credsCert1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test", "token_vault_privileged_access.0.credentials.#", "1"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccDeletingTheResourceSetsTheTokenEndpointAuthMethodToADefaultOnTheClient, t.Name()),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Client Credentials - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
				),
			},
		},
	})
}

const testAccImportClientWithSecretPost = `
resource "auth0_client" "my_test_client_secret" {
	name     = "Acceptance Test - Client Credentials Import"
	app_type = "non_interactive"
}

resource "auth0_client_credentials" "test_simple_client" {
	client_id             = auth0_client.my_test_client_secret.id
	authentication_method = "client_secret_post"
}
`

const testAccImportClientWithPrivateKeyJWT = `
resource "auth0_client" "my_test_client_jwt_ca" {
	name 	 = "Acceptance Test - Client Credentials Import"
	app_type = "non_interactive"

	jwt_configuration {
		alg = "RS256"
	}
}

resource "auth0_client_credentials" "test_jwt_ca_client" {
	client_id             = auth0_client.my_test_client_jwt_ca.id
	authentication_method = "private_key_jwt"

	private_key_jwt {
		credentials {
			credential_type = "public_key"
			algorithm       = "RS256"
			pem = <<EOF
%s
EOF
		}
	}
}
`

func TestAccClientCredentialsImport(t *testing.T) {
	if os.Getenv("AUTH0_DOMAIN") != acctest.RecordingsDomain {
		// The test runs only with recordings as it requires an initial setup.
		// If this test requires updating, the objects defined in the above configurations
		// should be manually added to your tenant, and the appropriate ids should be copied
		// into the test code as ImportStateId. These will be cleaned up by the test,
		// so you should copy the ids immediately before running `make test-acc-record`.
		// When running the recording, you may need to disable the call to `t.Skip()`.
		t.Skip()
	}

	credsCert, err := os.ReadFile("./../../../test/data/creds-cert-1.pem")
	require.NoError(t, err)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:             testAccImportClientWithSecretPost,
				ResourceName:       "auth0_client.my_test_client_secret",
				ImportState:        true,
				ImportStateId:      "ZZS635abxff29S7rJrTaRU1oVNdrQiLT",
				ImportStatePersist: true,
			},
			{
				Config:             testAccImportClientWithSecretPost,
				ResourceName:       "auth0_client_credentials.test_simple_client",
				ImportState:        true,
				ImportStateId:      "ZZS635abxff29S7rJrTaRU1oVNdrQiLT",
				ImportStatePersist: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Config: testAccImportClientWithSecretPost,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test_simple_client", "authentication_method", "client_secret_post"),
					resource.TestCheckResourceAttrSet("auth0_client_credentials.test_simple_client", "client_secret"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test_simple_client", "private_key_jwt.#", "0"),
				),
			},
			{
				Config:             testAccImportClientWithPrivateKeyJWT,
				ResourceName:       "auth0_client.my_test_client_jwt_ca",
				ImportState:        true,
				ImportStateId:      "UCc9x6EROad1v7wcdsX6B0dhhD7T0HhH",
				ImportStatePersist: true,
			},
			{
				Config:             fmt.Sprintf(testAccImportClientWithPrivateKeyJWT, credsCert),
				ResourceName:       "auth0_client_credentials.test_jwt_ca_client",
				ImportState:        true,
				ImportStateId:      "UCc9x6EROad1v7wcdsX6B0dhhD7T0HhH",
				ImportStatePersist: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("auth0_client_credentials.test_jwt_ca_client", plancheck.ResourceActionUpdate),
					},
				},
				Config: fmt.Sprintf(testAccImportClientWithPrivateKeyJWT, credsCert),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client_credentials.test_jwt_ca_client", "authentication_method", "private_key_jwt"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test_jwt_ca_client", "client_secret", ""),
					resource.TestCheckResourceAttr("auth0_client_credentials.test_jwt_ca_client", "private_key_jwt.#", "1"),
					resource.TestCheckResourceAttr("auth0_client_credentials.test_jwt_ca_client", "private_key_jwt.0.credentials.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.test_jwt_ca_client", "private_key_jwt.0.credentials.*", map[string]string{
						"credential_type": "public_key",
						"algorithm":       "RS256",
					}),
				),
			},
		},
	})
}
