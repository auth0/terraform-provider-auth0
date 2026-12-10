package client_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const testAccClientValidationOnInitiateLoginURIWithHTTP = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Initiate Login URI - {{.testName}}"
	initiate_login_uri = "http://example.com/login"
}
`

func TestAccClientInitiateLoginUriValidation(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: acctest.TestFactories(),
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccClientValidationOnInitiateLoginURIWithHTTP, t.Name()),
				ExpectError: regexp.MustCompile("to have a url with schema"),
			},
		},
	})
}

const testAccClientValidationOnMobile = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Mobile - {{.testName}}"
	mobile {
		android {
			# nothing specified, should throw validation error
		}
	}
}
`

func TestAccClientMobileValidationError(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: acctest.TestFactories(),
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccClientValidationOnMobile, t.Name()),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
		},
	})
}

const testAccClientValidationOnRefreshTokenLifetimeEqual = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Refresh Token Lifetime Validation"
	refresh_token {
		rotation_type       = "non-rotating"
		expiration_type     = "non-expiring"
		idle_token_lifetime = 42
		token_lifetime      = 42
	}
}
`

const testAccClientValidationOnRefreshTokenLifetimeGreater = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Refresh Token Lifetime Validation"
	refresh_token {
		rotation_type       = "non-rotating"
		expiration_type     = "non-expiring"
		idle_token_lifetime = 100
		token_lifetime      = 42
	}
}
`

func TestAccClientRefreshTokenLifetimeValidation(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      testAccClientValidationOnRefreshTokenLifetimeEqual,
				ExpectError: regexp.MustCompile("idle_token_lifetime.*must be less than token_lifetime"),
			},
			{
				Config:      testAccClientValidationOnRefreshTokenLifetimeGreater,
				ExpectError: regexp.MustCompile("idle_token_lifetime.*must be less than token_lifetime"),
			},
		},
	})
}

const testAccCreateMobileClient = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Mobile - {{.testName}}"
	app_type = "native"
	oidc_conformant = true
	token_exchange {
		allow_any_profile_of_type = ["custom_authentication"]
	}

	mobile {
		android {
			app_package_name = "com.example"
			sha256_cert_fingerprints = ["DE:AD:BE:EF"]
		}

		ios {
			team_id = "9JA89QQLNQ"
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
`

const testAccUpdateMobileClient = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Mobile - {{.testName}}"
	app_type = "native"

	oidc_conformant = true
	token_exchange {
		allow_any_profile_of_type = ["custom_authentication"]
	}

	mobile {
		android {
			app_package_name = "com.example"
			sha256_cert_fingerprints = ["DE:AD:BE:EF", "CA:DE:FF:AA"]
		}

		ios {
			team_id = "1111111111"
			app_bundle_identifier = "com.my.auth0.bundle"
		}
	}

	native_social_login {
		apple {
			enabled = false
		}

		facebook {
			enabled = true
		}

		google {
			enabled = false
		}
	}
}
`

const testAccUpdateMobileClientAgainByRemovingSomeFields = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Mobile - {{.testName}}"
	app_type = "native"

	oidc_conformant = true
	token_exchange {
		allow_any_profile_of_type = ["custom_authentication"]
	}
	mobile {
		android {
			app_package_name = "com.example"
			sha256_cert_fingerprints = ["DE:AD:BE:EF", "CA:DE:FF:AA"]
		}
	}

	native_social_login {
		facebook {
			enabled = false
		}
	}
}
`

const testAccChangeMobileClientToM2M = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Mobile - {{.testName}}"
	app_type = "non_interactive"

	oidc_conformant = true
	token_exchange {
		allow_any_profile_of_type = ["custom_authentication"]
	}
	native_social_login {
		apple {
			enabled = false
		}

		facebook {
			enabled = false
		}
	}
}
`

func TestAccClientMobile(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateMobileClient, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Mobile - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.0", "custom_authentication"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.app_package_name", "com.example"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.0", "DE:AD:BE:EF"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.team_id", "9JA89QQLNQ"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.app_bundle_identifier", "com.my.bundle.id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.0.enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateMobileClient, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Mobile - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.0", "custom_authentication"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.app_package_name", "com.example"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.0", "DE:AD:BE:EF"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.1", "CA:DE:FF:AA"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.team_id", "1111111111"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.app_bundle_identifier", "com.my.auth0.bundle"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.0.enabled", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateMobileClientAgainByRemovingSomeFields, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Mobile - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.0", "custom_authentication"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.app_package_name", "com.example"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.0", "DE:AD:BE:EF"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.1", "CA:DE:FF:AA"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.team_id", "1111111111"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.app_bundle_identifier", "com.my.auth0.bundle"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.0.enabled", "false"),
				),
			},
			{
				// This just makes sure that we can change the app type.
				//
				// To note also that we can't reset mobile to empty.
				// We need a different approach or wait until the API behaves differently.
				Config: acctest.ParseTestName(testAccChangeMobileClientToM2M, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Mobile - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.0", "custom_authentication"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.app_package_name", "com.example"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.0", "DE:AD:BE:EF"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.android.0.sha256_cert_fingerprints.1", "CA:DE:FF:AA"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.team_id", "1111111111"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.0.ios.0.app_bundle_identifier", "com.my.auth0.bundle"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.apple.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.facebook.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.0.google.0.enabled", "false"),
				),
			},
		},
	})
}

const testAccCreateClientWithRefreshToken = `
resource "auth0_resource_server" "my_resource_server" {
    name       = "Acceptance Test - Client Grant - {{.testName}}"
    identifier = "https://mrrt"
    skip_consent_for_verifiable_first_party_clients = true
    allow_offline_access = true
}

resource "auth0_resource_server_scope" "my_scope" {
    resource_server_identifier = auth0_resource_server.my_resource_server.identifier
    scope = "create:bar"
}

resource "auth0_client" "my_client" {
    name      = "Acceptance Test - Refresh Token - {{.testName}}"
    app_type  = "spa"
	is_first_party = true

    refresh_token {
        rotation_type   = "non-rotating"
        expiration_type = "non-expiring"
        leeway = 60
        token_lifetime = 256000
        infinite_token_lifetime = true
        infinite_idle_token_lifetime = true
        idle_token_lifetime = 128000
        policies {
            audience = auth0_resource_server.my_resource_server.identifier
            scope = ["create:bar"]
        }
    }

    depends_on = [auth0_resource_server_scope.my_scope]
}
`

const testAccUpdateClientWithRefreshToken = `
resource "auth0_resource_server" "my_resource_server" {
    name       = "Acceptance Test - Client Grant - {{.testName}}"
    identifier = "https://mrrt"
    skip_consent_for_verifiable_first_party_clients = true
    allow_offline_access = true
}

resource "auth0_resource_server_scope" "my_scope" {
    resource_server_identifier = auth0_resource_server.my_resource_server.identifier
    scope = "create:bar"
}

resource "auth0_client" "my_client" {
    name      = "Acceptance Test - Refresh Token - {{.testName}}"
    app_type  = "spa"
	is_first_party = true

    refresh_token {
        rotation_type   = "non-rotating"
        expiration_type = "non-expiring"
        leeway = 60
        token_lifetime = 256000
        infinite_token_lifetime = true
        infinite_idle_token_lifetime = true
        idle_token_lifetime = 128000
        policies {
            audience = auth0_resource_server.my_resource_server.identifier
            scope = []
        }
    }

    depends_on = [auth0_resource_server_scope.my_scope]
}
`

const testAccUpdateClientWithRefreshTokenWhenRemovedFromConfig = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Refresh Token - {{.testName}}"
	app_type  = "spa"
}
`

func TestAccClientRefreshToken(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithRefreshToken, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Refresh Token - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.rotation_type", "non-rotating"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.expiration_type", "non-expiring"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.policies.0.audience", "https://mrrt"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.policies.0.scope.0", "create:bar"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "refresh_token.0.leeway"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "refresh_token.0.token_lifetime"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "refresh_token.0.infinite_token_lifetime"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "refresh_token.0.infinite_idle_token_lifetime"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "refresh_token.0.idle_token_lifetime"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithRefreshToken, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Refresh Token - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.rotation_type", "non-rotating"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.expiration_type", "non-expiring"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.leeway", "60"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.token_lifetime", "256000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_idle_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.idle_token_lifetime", "128000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.policies.0.audience", "https://mrrt"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.policies.0.scope.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithRefreshTokenWhenRemovedFromConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Refresh Token - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.rotation_type", "non-rotating"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.expiration_type", "non-expiring"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.leeway", "60"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.token_lifetime", "256000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_idle_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.idle_token_lifetime", "128000"),
				),
			},
		},
	})
}

const testAccCreateClientWithJWTConfiguration = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - JWT Config - {{.testName}}"
	app_type  = "non_interactive"

	jwt_configuration {}
}
`

const testAccUpdateClientWithJWTConfiguration = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - JWT Config - {{.testName}}"
	app_type  = "non_interactive"

	jwt_configuration {
		lifetime_in_seconds = 300
		secret_encoded = true
		alg = "RS256"
		scopes = {
			foo = "bar"
		}
	}
}
`

const testAccUpdateClientWithJWTConfigurationEmpty = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - JWT Config - {{.testName}}"
	app_type  = "non_interactive"

	jwt_configuration {
		lifetime_in_seconds = 1
		secret_encoded = false
		alg = "RS256"
		scopes = {}
	}
}
`

const testAccUpdateClientWithJWTConfigurationRemoved = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - JWT Config - {{.testName}}"
	app_type  = "non_interactive"
}
`

func TestAccClientJWTConfiguration(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithJWTConfiguration, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - JWT Config - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "36000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithJWTConfiguration, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - JWT Config - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "300"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.foo", "bar"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithJWTConfigurationEmpty, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - JWT Config - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithJWTConfigurationRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - JWT Config - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "0"),
				),
			},
		},
	})
}

const testAccClientConfigCreateWithOnlyRequiredFields = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - {{.testName}}"
}
`

const testAccClientConfigUpdateAllFields = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - {{.testName}}"
	app_type = "non_interactive"
	description = "Test Application Long Description"
	cross_origin_loc = "https://example.com/cross-origin-loc"
	custom_login_page = "test"
	form_template = "test"
	initiate_login_uri = "https://example.com/login"
	logo_uri = "https://example.com/logoUri"
	organization_require_behavior = "no_prompt"
	organization_usage = "deny"
	require_pushed_authorization_requests = false
	skip_non_verifiable_callback_uri_confirmation_prompt = true
	sso = false
	sso_disabled = false
	custom_login_page_on = true
	is_first_party = true
	oidc_conformant = true
	client_aliases = [ "https://example.com/audience" ]
	callbacks = [ "https://example.com/callback" ]
	allowed_origins = [ "https://example.com" ]
	allowed_clients = [ "https://allowed.example.com" ]
	grant_types = [ "authorization_code", "http://auth0.com/oauth/grant-type/password-realm", "implicit", "password", "refresh_token" ]
	allowed_logout_urls = [ "https://example.com" ]
	web_origins = [ "https://example.com" ]
	client_metadata = {
		foo = "zoo"
	}
}
`

const testAccClientConfigUpdateSomeFieldsToEmpty = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - {{.testName}}"
	app_type = "non_interactive"
	description = ""
	cross_origin_loc = "https://example.com/cross-origin-loc"
	custom_login_page = ""
	form_template = ""
	initiate_login_uri = ""
	logo_uri = "https://another-example.com/logoUri"
	organization_require_behavior = "no_prompt"
	organization_usage = "deny"
	require_pushed_authorization_requests = false
	skip_non_verifiable_callback_uri_confirmation_prompt = false
	sso = true
	sso_disabled = true
	custom_login_page_on = true
	is_first_party = true
	oidc_conformant = true
	client_aliases = [ ]
	callbacks = [ ]
	allowed_origins = [ ]
	allowed_clients = [ ]
	grant_types = [ ]
	allowed_logout_urls = [ ]
	web_origins = [ ]
	client_metadata = {}
}
`

func TestAccClientConfig(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientConfigCreateWithOnlyRequiredFields, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "client_id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "description", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "cross_origin_loc", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "custom_login_page", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "form_template", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "initiate_login_uri", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "logo_uri", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_require_behavior", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_usage", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "sso", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "sso_disabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "custom_login_page_on", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_first_party", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_token_endpoint_ip_header_trusted", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "cross_origin_auth", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "signing_keys.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.#", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.0", "authorization_code"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.1", "implicit"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.2", "refresh_token"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.3", "client_credentials"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "36000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.%", "8"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.expiration_type", "non-expiring"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.idle_token_lifetime", "1296000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_idle_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.leeway", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.rotation_type", "non-rotating"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.token_lifetime", "2592000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_aliases.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "callbacks.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_logout_urls.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_origins.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_clients.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "web_origins.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "encryption_key.%", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientConfigUpdateAllFields, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "client_id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "description", "Test Application Long Description"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "cross_origin_loc", "https://example.com/cross-origin-loc"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "custom_login_page", "test"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "form_template", "test"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "initiate_login_uri", "https://example.com/login"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "logo_uri", "https://example.com/logoUri"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_require_behavior", "no_prompt"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_usage", "deny"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "sso", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "require_pushed_authorization_requests", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "sso_disabled", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "custom_login_page_on", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_first_party", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_token_endpoint_ip_header_trusted", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "cross_origin_auth", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "signing_keys.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.#", "5"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.0", "authorization_code"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.1", "http://auth0.com/oauth/grant-type/password-realm"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.2", "implicit"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.3", "password"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.4", "refresh_token"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "36000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.%", "8"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.expiration_type", "non-expiring"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.idle_token_lifetime", "1296000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_idle_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.leeway", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.rotation_type", "non-rotating"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.token_lifetime", "2592000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_aliases.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_aliases.0", "https://example.com/audience"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "callbacks.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "callbacks.0", "https://example.com/callback"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_logout_urls.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_logout_urls.0", "https://example.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_origins.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_origins.0", "https://example.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_clients.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_clients.0", "https://allowed.example.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "web_origins.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "web_origins.0", "https://example.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.foo", "zoo"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "encryption_key.%", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientConfigUpdateSomeFieldsToEmpty, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - %s", t.Name())),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "client_id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "description", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "cross_origin_loc", "https://example.com/cross-origin-loc"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "custom_login_page", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "form_template", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "initiate_login_uri", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "logo_uri", "https://another-example.com/logoUri"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_require_behavior", "no_prompt"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_usage", "deny"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "require_pushed_authorization_requests", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "sso", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "sso_disabled", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "custom_login_page_on", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_first_party", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_token_endpoint_ip_header_trusted", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "cross_origin_auth", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "mobile.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "native_social_login.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "signing_keys.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "grant_types.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.%", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.alg", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.lifetime_in_seconds", "36000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.scopes.%", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "jwt_configuration.0.secret_encoded", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.%", "8"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.expiration_type", "non-expiring"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.idle_token_lifetime", "1296000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_idle_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.infinite_token_lifetime", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.leeway", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.rotation_type", "non-rotating"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "refresh_token.0.token_lifetime", "2592000"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_aliases.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "callbacks.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_logout_urls.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_origins.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "allowed_clients.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "web_origins.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "encryption_key.%", "0"),
				),
			},
		},
	})
}

const testAccCreateClientWithAddonsAWS = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		aws {
			principal           = "arn:aws:iam::010616021751:saml-provider/idpname"
			role                = "arn:aws:iam::010616021751:role/foo"
			lifetime_in_seconds = 32000
		}
	}
}
`

const testAccUpdateClientWithAddonsAzureBlob = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		azure_blob {
			account_name       = "acmeorg"
			storage_access_key = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa=="
			container_name     = "my-container"
			blob_name          = "my-blob"
			expiration         = 10
			signed_identifier  = "id123"
			blob_read          = true
			blob_write         = true
			blob_delete        = true
			container_read     = true
			container_write    = true
			container_delete   = true
			container_list     = true
		}
	}
}
`

const testAccUpdateClientWithAddonsAzureSB = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		azure_sb {
			namespace    = "acmeorg"
			sas_key_name = "my-policy"
			sas_key      = "my-key"
			entity_path  = "my-queue"
			expiration   = 10
		}
	}
}
`

const testAccUpdateClientWithAddonsRMS = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		rms {
			url = "https://example.com"
		}
	}
}
`

const testAccUpdateClientWithAddonsMSCRM = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		mscrm {
			url = "https://example.com"
		}
	}
}
`

const testAccUpdateClientWithAddonsSlack = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		slack {
			team = "acmeorg"
		}
	}
}
`

const testAccUpdateClientWithAddonsSentry = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		sentry {
			org_slug = "acmeorg"
			base_url = ""
		}
	}
}
`

const testAccUpdateClientWithAddonsEchoSign = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		echosign {
			domain = "acmeorg"
		}
	}
}
`

const testAccUpdateClientWithAddonsEgnyte = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		egnyte {
			domain = "acmeorg"
		}
	}
}
`

const testAccUpdateClientWithAddonsFirebase = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		firebase {
			secret              = "secret"
			private_key_id      = "private-key-id"
			private_key         = "private-key"
			client_email        = "service-account"
			lifetime_in_seconds = 7200
		}
	}
}
`

const testAccUpdateClientWithAddonsNewRelic = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		newrelic {
			account = "123456"
		}
	}
}
`

const testAccUpdateClientWithAddonsOffice365 = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		office365 {
			domain     = "acmeorg"
			connection = "Username-Password-Authentication"
		}
	}
}
`

const testAccUpdateClientWithAddonsSalesforce = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		salesforce {
			entity_id = "https://acme-org.com"
		}

		salesforce_api {
			client_id             = "client-id"
			principal             = "principal"
			community_name        = "community-name"
			community_url_section = "community-url-section"
		}

		salesforce_sandbox_api {
			client_id             = "client-id"
			principal             = "principal"
			community_name        = "community-name"
			community_url_section = "community-url-section"
		}
	}
}
`

const testAccUpdateClientWithAddonsLayer = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		layer {
			provider_id = "provider-id"
			key_id      = "key-id"
			private_key = "private-key"
			principal   = "principal"
			expiration  = 10
		}
	}
}
`

const testAccUpdateClientWithAddonsSAPAPI = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		sap_api {
			client_id              = "client-id"
			username_attribute     = "email"
			token_endpoint_url     = "https://example.com"
			scope                  = "use:api"
			service_password       = "123456"
			name_identifier_format = "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified"
		}
	}
}
`

const testAccUpdateClientWithAddonsSharepoint = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		sharepoint {
			url          = "https://example.com:123"
			external_url = [ "https://example.com/v2" ]
		}
	}
}
`

const testAccUpdateClientWithAddonsSpringCM = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		springcm {
			acs_url = "https://example.com"
		}
	}
}
`

const testAccUpdateClientWithAddonsWAMS = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		wams {
			master_key = "master-key"
		}
	}
}
`

const testAccUpdateClientWithAddonsZendesk = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		zendesk {
			account_name = "acmeorg"
		}
	}
}
`

const testAccUpdateClientWithAddonsZoom = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		zoom {
			account = "acmeorg"
		}
	}
}
`

const testAccUpdateClientWithAddonsSSOIntegration = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		sso_integration {
			name    = "my-sso"
			version = "0.1.0"
		}
	}
}
`

const testAccUpdateClientWithSAMLPEmpty = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		samlp {}
	}
}
`

const testAccUpdateClientWithSAMLPUpdated = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		samlp {
			issuer                             = "https://tableau-server-test.domain.eu.com/api/v1"
			audience                           = "https://tableau-server-test.domain.eu.com/audience-different"
			destination                        = "https://tableau-server-test.domain.eu.com/destination"
			digest_algorithm                   = "sha256"
			lifetime_in_seconds                = 3600
			name_identifier_format             = "urn:oasis:names:tc:SAML:2.0:attrname-format:basic"
			name_identifier_probes             = [ "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress" ]
			create_upn_claim                   = false
			passthrough_claims_with_no_mapping = false
			map_unknown_claims_as_is           = false
			map_identities                     = false
			typed_attributes                   = false
			sign_response                      = false
			include_attribute_name_format      = false
			recipient                          = "https://tableau-server-test.domain.eu.com/recipient-different"
			signing_cert                       = "-----BEGIN PUBLIC KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"
			signature_algorithm                = "rsa-sha256"
			authn_context_class_ref            = "context"
			binding                            = "binding"

			mappings = {
				email = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"
				name  = "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"
			}

			logout {
				callback    = "https://example.com/callback"
				slo_enabled = true
			}
		}
	}
}
`

const testAccUpdateClientWithAddonsThatRequireNoConfig = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {
		box {}
		cloudbees {}
		concur {}
		dropbox {}
		wsfed {}
	}
}
`

const testAccUpdateClientWithAddonsRemoved = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - SSO Integration - {{.testName}}"
	app_type = "sso_integration"

	addons {}
}
`

func TestAccClientAddons(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithAddonsAWS, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.0.principal", "arn:aws:iam::010616021751:saml-provider/idpname"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.0.role", "arn:aws:iam::010616021751:role/foo"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.0.lifetime_in_seconds", "32000"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsAzureBlob, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.account_name", "acmeorg"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.storage_access_key", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa=="),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.container_name", "my-container"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.blob_name", "my-blob"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.expiration", "10"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.signed_identifier", "id123"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.blob_read", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.blob_write", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.blob_delete", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.container_read", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.container_write", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.container_delete", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.0.container_list", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsAzureSB, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.0.namespace", "acmeorg"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.0.sas_key_name", "my-policy"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.0.sas_key", "my-key"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.0.entity_path", "my-queue"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.0.expiration", "10"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsRMS, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.0.url", "https://example.com"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsMSCRM, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.0.url", "https://example.com"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSlack, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.0.team", "acmeorg"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSentry, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.0.org_slug", "acmeorg"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.0.base_url", ""),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsEchoSign, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.0.domain", "acmeorg"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsEgnyte, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.0.domain", "acmeorg"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsFirebase, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.0.secret", "secret"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.0.private_key_id", "private-key-id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.0.private_key", "private-key"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.0.client_email", "service-account"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.0.lifetime_in_seconds", "7200"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsNewRelic, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.0.account", "123456"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsOffice365, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.0.domain", "acmeorg"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.0.connection", "Username-Password-Authentication"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSalesforce, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.0.entity_id", "https://acme-org.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.0.client_id", "client-id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.0.principal", "principal"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.0.community_name", "community-name"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.0.community_url_section", "community-url-section"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.0.client_id", "client-id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.0.principal", "principal"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.0.community_name", "community-name"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.0.community_url_section", "community-url-section"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsLayer, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.0.provider_id", "provider-id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.0.key_id", "key-id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.0.private_key", "private-key"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.0.principal", "principal"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.0.expiration", "10"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSAPAPI, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.0.client_id", "client-id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.0.username_attribute", "email"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.0.token_endpoint_url", "https://example.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.0.scope", "use:api"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.0.service_password", "123456"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.0.name_identifier_format", "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSharepoint, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.0.url", "https://example.com:123"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.0.external_url.0", "https://example.com/v2"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSpringCM, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.0.acs_url", "https://example.com"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsWAMS, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.0.master_key", "master-key"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsZendesk, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.0.account_name", "acmeorg"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsZoom, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.0.account", "acmeorg"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsSSOIntegration, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.0.name", "my-sso"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.0.version", "0.1.0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSAMLPUpdated, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.issuer", "https://tableau-server-test.domain.eu.com/api/v1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.audience", "https://tableau-server-test.domain.eu.com/audience-different"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.destination", "https://tableau-server-test.domain.eu.com/destination"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.digest_algorithm", "sha256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.lifetime_in_seconds", "3600"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.name_identifier_format", "urn:oasis:names:tc:SAML:2.0:attrname-format:basic"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.name_identifier_probes.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.name_identifier_probes.0", "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.create_upn_claim", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.passthrough_claims_with_no_mapping", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.map_unknown_claims_as_is", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.map_identities", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.typed_attributes", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.sign_response", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.include_attribute_name_format", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.recipient", "https://tableau-server-test.domain.eu.com/recipient-different"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.signing_cert", "-----BEGIN PUBLIC KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.signature_algorithm", "rsa-sha256"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.authn_context_class_ref", "context"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.binding", "binding"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.mappings.%", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.mappings.email", "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.mappings.name", "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.logout.0.callback", "https://example.com/callback"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.logout.0.slo_enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSAMLPEmpty, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.digest_algorithm", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.name_identifier_format", ""),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.create_upn_claim", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.passthrough_claims_with_no_mapping", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.map_unknown_claims_as_is", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.map_identities", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.typed_attributes", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.sign_response", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.include_attribute_name_format", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.0.signature_algorithm", ""),
					resource.TestCheckResourceAttrWith("auth0_client.my_client", "addons.0.samlp.0.mappings.%", func(value string) error {
						if value == "0" {
							return fmt.Errorf("expected mappings to not be empty as per default")
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith("auth0_client.my_client", "addons.0.samlp.0.name_identifier_probes.#", func(value string) error {
						if value == "0" {
							return fmt.Errorf("expected name_identifier_probes to not be empty as per default")
						}
						return nil
					}),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.samlp.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithAddonsThatRequireNoConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - SSO Integration - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "sso_integration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.aws.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_blob.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.azure_sb.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.rms.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.mscrm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.slack.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sentry.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.echosign.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.egnyte.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.firebase.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.newrelic.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.office365.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.salesforce_sandbox_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.layer.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sap_api.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sharepoint.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.springcm.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wams.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zendesk.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.zoom.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.sso_integration.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.box.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.cloudbees.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.concur.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.dropbox.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "addons.0.wsfed.#", "1"),
				),
			},
		},
	})
}

func TestAccClientMetadataBehavior(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(`
					resource "auth0_client" "my_client" {
						name = "Acceptance Test - Metadata - {{.testName}}"
						client_metadata = {
							foo = "zoo"
							bar = "baz"
						}
					}`, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Metadata - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.foo", "zoo"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.bar", "baz"),
				),
			},
			{
				Config: acctest.ParseTestName(`
					resource "auth0_client" "my_client" {
						name = "Acceptance Test - Metadata - {{.testName}}"
						client_metadata = {
							foo = "newZooButOldFoo"
							newBar = "newBaz"
						}
					}`, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Metadata - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.foo", "newZooButOldFoo"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.newBar", "newBaz"),
				),
			},
			{
				Config: acctest.ParseTestName(`
					resource "auth0_client" "my_client" {
						name = "Acceptance Test - Metadata - {{.testName}}"
						client_metadata = {
							bar = "baz"
						}
					}`, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Metadata - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.bar", "baz"),
				),
			},
			{
				Config: acctest.ParseTestName(`
					resource "auth0_client" "my_client" {
						name = "Acceptance Test - Metadata - {{.testName}}"
						client_metadata = { }
					}`, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Metadata - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_metadata.%", "0"),
				),
			},
		},
	})
}

const testAccCreateClientWithIsTokenEndpointIPHeaderTrustedSetToTrue = `
resource "auth0_client" "my_client_ip_header" {
  name = "Test IP Header Trusted - {{.testName}}"

  is_token_endpoint_ip_header_trusted = true
}
`

const testAccImportClientCredentialsForClientWithIsTokenEndpointIPHeaderTrustedSetToTrueOnCreate = `
resource "auth0_client" "my_client_ip_header" {
  name = "Test IP Header Trusted - {{.testName}}"

  is_token_endpoint_ip_header_trusted = true
}

resource "auth0_client_credentials" "my_client_ip_header_credentials" {
  client_id = auth0_client.my_client_ip_header.id

  authentication_method = "client_secret_post"
}
`

const testAccCreateNativeClientDefault = `
resource "auth0_client" "my_native_client" {
	name            = "Test Device Code Grant - {{.testName}}"
	app_type        = "native"
	grant_types     = ["urn:ietf:params:oauth:grant-type:device_code"]
	oidc_conformant = true
}
`

const testAccImportClientCredentialsForNativeClientDefault = `
resource "auth0_client" "my_native_client" {
	name            = "Test Device Code Grant - {{.testName}}"
	app_type        = "native"
	grant_types     = ["urn:ietf:params:oauth:grant-type:device_code"]
	oidc_conformant = true
}

resource "auth0_client_credentials" "my_native_client_credentials" {
  client_id = auth0_client.my_native_client.id

  authentication_method = "none"
}
`

const testAccCreateRegularWebAppClientDefault = `
resource "auth0_client" "my_rwa_client" {
	name            = "Test Regular Web Defaults - {{.testName}}"
	app_type        = "regular_web"
}
`

const testAccImportClientCredentialsForRegularWebAppClientDefault = `
resource "auth0_client" "my_rwa_client" {
	name            = "Test Regular Web Defaults - {{.testName}}"
	app_type        = "regular_web"
}

resource "auth0_client_credentials" "my_rwa_client_credentials" {
  client_id = auth0_client.my_rwa_client.id

  authentication_method = "client_secret_post"
}
`

func TestAccClientCanSetDefaultAuthMethodOnCreate(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithIsTokenEndpointIPHeaderTrustedSetToTrue, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header", "name", fmt.Sprintf("Test IP Header Trusted - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header", "is_token_endpoint_ip_header_trusted", "true"),
				),
			},
			{
				Config:       acctest.ParseTestName(testAccImportClientCredentialsForClientWithIsTokenEndpointIPHeaderTrustedSetToTrueOnCreate, t.Name()),
				ResourceName: "auth0_client_credentials.my_client_ip_header_credentials",
				ImportState:  true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					clientID, err := acctest.ExtractResourceAttributeFromState(state, "auth0_client.my_client_ip_header", "id")
					assert.NoError(t, err)
					return clientID, nil
				},
				ImportStatePersist: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header", "name", fmt.Sprintf("Test IP Header Trusted - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header", "is_token_endpoint_ip_header_trusted", "true"),
					resource.TestCheckTypeSetElemAttrPair("auth0_client_credentials.my_client_ip_header_credentials", "client_id", "auth0_client.my_client_ip_header", "id"),
					resource.TestCheckResourceAttr("auth0_client_credentials.my_client_ip_header_credentials", "authentication_method", "client_secret_post"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccCreateClientWithIsTokenEndpointIPHeaderTrustedSetToTrue, t.Name()), // Needed to reset the testing framework after the import state.
			},
			{
				Config: acctest.ParseTestName(testAccCreateNativeClientDefault, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "name", fmt.Sprintf("Test Device Code Grant - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "grant_types.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "grant_types.0", "urn:ietf:params:oauth:grant-type:device_code"),
				),
			},
			{
				Config:       acctest.ParseTestName(testAccImportClientCredentialsForNativeClientDefault, t.Name()),
				ResourceName: "auth0_client_credentials.my_native_client_credentials",
				ImportState:  true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					clientID, err := acctest.ExtractResourceAttributeFromState(state, "auth0_client.my_native_client", "id")
					assert.NoError(t, err)
					return clientID, nil
				},
				ImportStatePersist: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "name", fmt.Sprintf("Test Device Code Grant - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "grant_types.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_native_client", "grant_types.0", "urn:ietf:params:oauth:grant-type:device_code"),
					resource.TestCheckTypeSetElemAttrPair("auth0_client_credentials.my_native_client_credentials", "client_id", "auth0_client.my_native_client", "id"),
					resource.TestCheckResourceAttr("auth0_client_credentials.my_native_client_credentials", "authentication_method", "none"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccCreateNativeClientDefault, t.Name()), // Needed to reset the testing framework after the import state.
			},
			{
				Config: acctest.ParseTestName(testAccCreateRegularWebAppClientDefault, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_rwa_client", "name", fmt.Sprintf("Test Regular Web Defaults - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_rwa_client", "app_type", "regular_web"),
				),
			},
			{
				Config:       acctest.ParseTestName(testAccImportClientCredentialsForRegularWebAppClientDefault, t.Name()),
				ResourceName: "auth0_client_credentials.my_rwa_client_credentials",
				ImportState:  true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					clientID, err := acctest.ExtractResourceAttributeFromState(state, "auth0_client.my_rwa_client", "id")
					assert.NoError(t, err)
					return clientID, nil
				},
				ImportStatePersist: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_rwa_client", "name", fmt.Sprintf("Test Regular Web Defaults - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_rwa_client", "app_type", "regular_web"),
					resource.TestCheckTypeSetElemAttrPair("auth0_client_credentials.my_rwa_client_credentials", "client_id", "auth0_client.my_rwa_client", "id"),
					resource.TestCheckResourceAttr("auth0_client_credentials.my_rwa_client_credentials", "authentication_method", "client_secret_post"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccCreateRegularWebAppClientDefault, t.Name()), // Needed to reset the testing framework after the import state.
			},
		},
	})
}

const testAccClientWithoutStoredTokenEndpointAuthMethod = `
resource "auth0_client" "my_client_ip_header_update" {
  name     = "Test IP Header Trusted Update - {{.testName}}"
  app_type = "rms"
}

data "auth0_client" "my_client_ip_header_update" {
  client_id          = auth0_client.my_client_ip_header_update.id
  hide_client_secret = true
  depends_on         = [auth0_client.my_client_ip_header_update]
}
`

const testAccClientEnableTrustedIPHeaderWithoutStoredAuthMethod = `
resource "auth0_client" "my_client_ip_header_update" {
  name                                = "Test IP Header Trusted Update - {{.testName}}"
  app_type                            = "rms"
  is_token_endpoint_ip_header_trusted = true
}

data "auth0_client" "my_client_ip_header_update" {
  client_id          = auth0_client.my_client_ip_header_update.id
  hide_client_secret = true
  depends_on         = [auth0_client.my_client_ip_header_update]
}
`

func TestAccClientCanSetDefaultAuthMethodOnUpdate(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientWithoutStoredTokenEndpointAuthMethod, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header_update", "app_type", "rms"),
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header_update", "is_token_endpoint_ip_header_trusted", "false"),
					resource.TestCheckResourceAttr("data.auth0_client.my_client_ip_header_update", "token_endpoint_auth_method", ""),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientEnableTrustedIPHeaderWithoutStoredAuthMethod, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header_update", "app_type", "rms"),
					resource.TestCheckResourceAttr("auth0_client.my_client_ip_header_update", "is_token_endpoint_ip_header_trusted", "true"),
					resource.TestCheckResourceAttr("data.auth0_client.my_client_ip_header_update", "token_endpoint_auth_method", "client_secret_basic"),
				),
			},
		},
	})
}

const testAccCreateClientWithDefaultOrganization = `
resource "auth0_organization" "my_org" {
	name         = "temp-org"
	display_name = "temp-org"
}

data "auth0_organization" "my_org" {
	depends_on = [ resource.auth0_organization.my_org ]
	name = "temp-org"
}

resource "auth0_client" "my_client" {
	depends_on = [ data.auth0_organization.my_org ]
    name = "Acceptance Test - DefaultOrganization - {{.testName}}"
    default_organization {
        flows = ["client_credentials"]
        organization_id = data.auth0_organization.my_org.id
    }
}
`

const testAccUpdateClientWithDefaultOrganization = `
resource "auth0_organization" "my_new_org" {
	name         = "temp-new-org"
	display_name = "temp-new-org"
}

data "auth0_organization" "my_new_org" {
	depends_on = [ resource.auth0_organization.my_new_org ]
	name = "temp-new-org"
}

resource "auth0_client" "my_client" {
	depends_on = [ data.auth0_organization.my_new_org ]
    name = "Acceptance Test - DefaultOrganization - {{.testName}}"
    default_organization {
        flows = ["client_credentials"]
        organization_id = data.auth0_organization.my_new_org.id
    }
}
`

const testAccUpdateClientRemoveDefaultOrganization = `
resource "auth0_client" "my_client" {
    name = "Acceptance Test - DefaultOrganization - {{.testName}}"
    default_organization {
		disable = true
    }
}
`

const testAccUpdateClientDefaultOrganizationFlowsOnly = `
resource "auth0_client" "my_client" {
   name = "Acceptance Test - DefaultOrganization - {{.testName}}"
   default_organization {
		flows = ["client_credentials"]
   }
}
`

const testAccUpdateClientDefaultOrganizationOrgIDOnly = `
resource "auth0_client" "my_client" {
   name = "Acceptance Test - DefaultOrganization - {{.testName}}"
   default_organization {
       organization_id = "org_z5YvxlXPO0NspoIa"
   }
}
`

const testAccCreateClientWithTokenQuota = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Token Quota - {{.testName}}"
	app_type  = "non_interactive"
	token_quota {
		client_credentials {
			enforce = true
			per_hour = 100
			per_day = 2000
		}
	}
}
`

const testAccUpdateClientWithTokenQuota = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Token Quota - {{.testName}}"
	app_type  = "non_interactive"
	token_quota {
		client_credentials {
			enforce = false
			per_hour = 50
			per_day = 1000
		}
	}
}
`

const testAccClientWithTokenQuotaRemoved = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Token Quota - {{.testName}}"
	app_type  = "non_interactive"
}
`

func TestAccClientTokenQuota(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithTokenQuota, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Token Quota - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.0.enforce", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.0.per_hour", "100"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.0.per_day", "2000"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithTokenQuota, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Token Quota - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.0.enforce", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.0.per_hour", "50"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.0.client_credentials.0.per_day", "1000"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientWithTokenQuotaRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Token Quota - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_quota.#", "0"),
				),
			},
		},
	})
}

func TestAccClientWithDefaultOrganization(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithDefaultOrganization, t.Name()),
				Check: resource.ComposeTestCheckFunc(

					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - DefaultOrganization - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "default_organization.0.flows.0", "client_credentials"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "default_organization.0.organization_id"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithDefaultOrganization, t.Name()),
				Check: resource.ComposeTestCheckFunc(

					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - DefaultOrganization - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "default_organization.0.flows.0", "client_credentials"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "default_organization.0.organization_id"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientRemoveDefaultOrganization, t.Name()),
				Check: resource.ComposeTestCheckFunc(

					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - DefaultOrganization - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "default_organization.0.disable", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "default_organization.0.flows.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "default_organization.0.organization_id", ""),
				),
			},
			{
				Config:      acctest.ParseTestName(testAccUpdateClientDefaultOrganizationFlowsOnly, t.Name()),
				ExpectError: regexp.MustCompile("400 Bad Request"),
			},
			{
				Config:      acctest.ParseTestName(testAccUpdateClientDefaultOrganizationOrgIDOnly, t.Name()),
				ExpectError: regexp.MustCompile("400 Bad Request"),
			},
		},
	})
}

const testAccCreateClientWithOIDCLogout = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - OIDC Logout - {{.testName}}"
	app_type  = "spa"

	oidc_logout {
    	backchannel_logout_urls = ["https://auth0.test/all/logout"]
		backchannel_logout_initiators {
			mode = "all"
		}
		backchannel_logout_session_metadata {
			include = true
		}
    }
}
`

const testAccUpdateClientWithOIDCLogout = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - OIDC Logout - {{.testName}}"
	app_type  = "spa"

	oidc_logout {
		backchannel_logout_urls = ["https://auth0.test/custom/logout"]
		backchannel_logout_initiators {
			mode = "custom"
			selected_initiators = ["rp-logout", "idp-logout", "password-changed", "session-expired"]
		}
		backchannel_logout_session_metadata {
			include = false
		}
	}
}
`
const testAccUpdateClientWithOIDCLogoutWhenRemovedFromConfig = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - OIDC Logout - {{.testName}}"
	app_type  = "spa"
}
`

func TestAccClientOIDCLogout(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithOIDCLogout, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - OIDC Logout - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_urls.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_urls.0", "https://auth0.test/all/logout"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_initiators.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_initiators.0.mode", "all"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_initiators.0.selected_initiators.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_session_metadata.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_session_metadata.0.include", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithOIDCLogout, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - OIDC Logout - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_urls.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_urls.0", "https://auth0.test/custom/logout"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_initiators.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_initiators.0.mode", "custom"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_initiators.0.selected_initiators.#", "4"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_session_metadata.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.0.backchannel_logout_session_metadata.0.include", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithOIDCLogoutWhenRemovedFromConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - OIDC Logout - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_logout.#", "0"),
				),
			},
		},
	})
}

const testAccCreateClientWithSessionTransfer = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {

	}
}`

const testAccUpdateClientWithSessionTransfer = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {
		can_create_session_transfer_token = true
		allowed_authentication_methods = ["cookie", "query"]
		enforce_device_binding = "asn"
		allow_refresh_token               = true
		enforce_online_refresh_tokens     = false
		enforce_cascade_revocation        = false
	}
}`

const testAccUpdateClientWithSessionTransfer1 = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {
		can_create_session_transfer_token = false
		enforce_device_binding = "none"
		allowed_authentication_methods = []
	}
}`

const testAccUpdateClientWithSessionTransfer2 = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {
		can_create_session_transfer_token = true
		enforce_device_binding = "ip"
		allowed_authentication_methods = ["query"]
	}
}`

const testAccUpdateClientWithSessionTransfer3 = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
}`

const testAccUpdateClientWithSessionTransferFalse = `
resource "auth0_client" "my_client" {
  name      = "Acceptance Test - Session Transfer - {{.testName}}"
  app_type  = "native"
  session_transfer {
    can_create_session_transfer_token = false
    allowed_authentication_methods    = []
    enforce_device_binding            = "none"
    allow_refresh_token               = false
	enforce_online_refresh_tokens     = false
	enforce_cascade_revocation        = false
  }
}
`

const testAccClientSessionTransferDelegation = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {
		can_create_session_transfer_token = true
		delegation {
			allow_delegated_access = true
			enforce_device_binding = "asn"
		}
	}
}
`

const testAccClientSessionTransferDelegationUpdate = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {
		can_create_session_transfer_token = true
		delegation {
			allow_delegated_access = false
			enforce_device_binding = "ip"
		}
	}
}
`

const testAccClientSessionTransferDelegationRemoved = `
resource "auth0_client" "my_client" {
	name      = "Acceptance Test - Session Transfer - {{.testName}}"
	app_type  = "native"
	session_transfer {
		can_create_session_transfer_token = true
	}
}
`

func TestAccClientSessionTransfer(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithSessionTransfer, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Session Transfer - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.can_create_session_transfer_token", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allowed_authentication_methods.#", "0"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_device_binding", "ip"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allow_refresh_token", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_online_refresh_tokens", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_cascade_revocation", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSessionTransfer, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Session Transfer - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.can_create_session_transfer_token", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allowed_authentication_methods.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_device_binding", "asn"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allow_refresh_token", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_online_refresh_tokens", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_cascade_revocation", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSessionTransfer1, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Session Transfer - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.can_create_session_transfer_token", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_device_binding", "none"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allowed_authentication_methods.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSessionTransfer2, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Session Transfer - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.can_create_session_transfer_token", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_device_binding", "ip"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allowed_authentication_methods.0", "query"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSessionTransfer3, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Session Transfer - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "native"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSessionTransferFalse, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Session Transfer - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.allow_refresh_token", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_online_refresh_tokens", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.enforce_cascade_revocation", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSessionTransferDelegation, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.allow_delegated_access", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.enforce_device_binding", "asn"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSessionTransferDelegationUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.allow_delegated_access", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.enforce_device_binding", "ip"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSessionTransferDelegation, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					// Re-establish delegation so the next two steps exercise removal.
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.allow_delegated_access", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.enforce_device_binding", "asn"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSessionTransferDelegationRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					// Removing only the delegation block while keeping session_transfer
					// sends an explicit {session_transfer:{delegation:null}} PATCH,
					// clearing delegation on the API while siblings persist.
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.can_create_session_transfer_token", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSessionTransferDelegation, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					// Set delegation again, then remove the whole session_transfer block
					// in the next step to verify the block (with delegation) is cleared.
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.0.delegation.0.allow_delegated_access", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithSessionTransfer3, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					// Removing the entire session_transfer block (which contained a
					// delegation sub-block) is handled by isSessionTransferNull; the
					// delegation-null guard must not double-fire. The whole block goes.
					resource.TestCheckResourceAttr("auth0_client.my_client", "session_transfer.#", "0"),
				),
			},
		},
	})
}

const testAccClientResourceServer = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - Resource Server - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}

resource "auth0_client" "my_client" {
  depends_on = [ auth0_resource_server.my_resource_server ]

	name = "Acceptance Test - Resource Server Client - {{.testName}}"
	app_type = "resource_server"
	resource_server_identifier = auth0_resource_server.my_resource_server.identifier
}
`

func TestAccClientResourceServer(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientResourceServer, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "resource_server"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "resource_server_identifier", fmt.Sprintf("https://uat.api.terraform-provider-auth0.com/%s", t.Name())),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "client_id"),
				),
			},
		},
	})
}

const testAccClientOnBehalfOfTokenExchange = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - On-Behalf-Of Token Exchange - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}

resource "auth0_client" "my_client" {
	depends_on = [auth0_resource_server.my_resource_server]

	name                       = "Acceptance Test - On-Behalf-Of Token Exchange - {{.testName}}"
	app_type                   = "resource_server"
	oidc_conformant            = true
	resource_server_identifier = auth0_resource_server.my_resource_server.identifier
	token_exchange {
		allow_any_profile_of_type = ["on_behalf_of_token_exchange"]
	}
}
`

func TestAccClientOnBehalfOfTokenExchange(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientOnBehalfOfTokenExchange, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - On-Behalf-Of Token Exchange - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "resource_server"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.0", "on_behalf_of_token_exchange"),
				),
			},
		},
	})
}

const testAccClientMixedTokenExchangeProfiles = `
resource "auth0_resource_server" "my_resource_server" {
	name       = "Acceptance Test - Mixed Token Exchange - {{.testName}}"
	identifier = "https://uat.api.terraform-provider-auth0.com/{{.testName}}"
}

resource "auth0_client" "my_client" {
	depends_on = [auth0_resource_server.my_resource_server]

	name                       = "Acceptance Test - Mixed Token Exchange - {{.testName}}"
	app_type                   = "resource_server"
	oidc_conformant            = true
	resource_server_identifier = auth0_resource_server.my_resource_server.identifier
	token_exchange {
		allow_any_profile_of_type = ["custom_authentication", "on_behalf_of_token_exchange"]
	}
}
`

func TestAccClientMixedTokenExchangeProfiles(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientMixedTokenExchangeProfiles, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Mixed Token Exchange - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "resource_server"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.0", "custom_authentication"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "token_exchange.0.allow_any_profile_of_type.1", "on_behalf_of_token_exchange"),
				),
			},
		},
	})
}

func TestAccClientTokenExchangeValidationError(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: acctest.TestFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Invalid Token Exchange"
	token_exchange {
		allow_any_profile_of_type = ["invalid_profile_type"]
	}
}
`,
				ExpectError: regexp.MustCompile(`expected .+ to be one of`),
			},
		},
	})
}

const testAccClientSkipPromptNullConfig = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - {{.testName}}"
	app_type = "spa"
	# skip_non_verifiable_callback_uri_confirmation_prompt not specified (null)
}
`

const testAccClientSkipPromptTrueConfig = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - {{.testName}}"
	app_type = "spa"
	skip_non_verifiable_callback_uri_confirmation_prompt = true
}
`

const testAccClientSkipPromptFalseConfig = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - {{.testName}}"
	app_type = "spa"
	skip_non_verifiable_callback_uri_confirmation_prompt = false
}`

const testAccClientSkipPromptNullConfig1 = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - {{.testName}}"
	app_type = "spa"
	skip_non_verifiable_callback_uri_confirmation_prompt = null
}
`

func TestAccClientSkipPrompt(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientSkipPromptNullConfig1, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "null"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSkipPromptTrueConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSkipPromptNullConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "null"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSkipPromptFalseConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientSkipPromptNullConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Skip Non-Verifiable Callback URI Confirmation Prompt - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "spa"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "skip_non_verifiable_callback_uri_confirmation_prompt", "null"),
				),
			},
		},
	})
}

const testAccClientWithAsyncApprovalChannels = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - CIBA Async Approval - {{.testName}}"
	app_type = "non_interactive"

	async_approval_notification_channels = [
		"email"
	]
}
`

const testAccClientWithoutAsyncApprovalChannelsUpdate = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - CIBA Async Approval - {{.testName}}"
	app_type = "non_interactive"
}
`

const testAccClientWithAsyncApprovalChannelsUpdate = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - CIBA Async Approval - {{.testName}}"
	app_type = "non_interactive"

	async_approval_notification_channels = [
		"email",
		"guardian-push"
	]
}
`

const testAccClientWithEmptyAsyncApprovalChannelsUpdate = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - CIBA Async Approval - {{.testName}}"
	app_type = "non_interactive"

	async_approval_notification_channels = []
}
`

func TestAccClientAsyncApprovalNotificationChannels(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientWithAsyncApprovalChannels, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - CIBA Async Approval - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.0", "email"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientWithoutAsyncApprovalChannelsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - CIBA Async Approval - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientWithAsyncApprovalChannelsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - CIBA Async Approval - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.0", "email"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.1", "guardian-push"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientWithEmptyAsyncApprovalChannelsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - CIBA Async Approval - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "non_interactive"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.#", "0"),
				),
			},
		},
	})
}

const testAccClientWithMyAccountAsyncApprovalChannel = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - CIBA Async Approval My Account - {{.testName}}"
	app_type = "non_interactive"

	async_approval_notification_channels = [
		"my-account"
	]
}
`

const testAccClientWithMyAccountAndGuardianAsyncApprovalChannels = `
resource "auth0_client" "my_client" {
	name     = "Acceptance Test - CIBA Async Approval My Account - {{.testName}}"
	app_type = "non_interactive"

	async_approval_notification_channels = [
		"my-account",
		"guardian-push"
	]
}
`

func TestAccClientMyAccountAsyncApprovalChannel(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientWithMyAccountAsyncApprovalChannel, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.0", "my-account"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientWithMyAccountAndGuardianAsyncApprovalChannels, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.0", "my-account"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "async_approval_notification_channels.1", "guardian-push"),
				),
			},
		},
	})
}

const testAccClientWithOrganizationDiscoveryMethods = `
resource "auth0_client" "my_client" {
	name                          = "Acceptance Test - Org Discovery Methods - {{.testName}}"
	organization_discovery_methods = [
		"organization_name"
	]
}
`

const testAccClientWithEmptyOrganizationDiscoveryMethodsUpdate = `
resource "auth0_client" "my_client" {
	name                          = "Acceptance Test - Org Discovery Methods - {{.testName}}"
	organization_discovery_methods = []
}
`

func TestAccClientOrganizationDiscoveryMethods(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientWithOrganizationDiscoveryMethods, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Org Discovery Methods - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_discovery_methods.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_discovery_methods.0", "organization_name"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientWithEmptyOrganizationDiscoveryMethodsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Org Discovery Methods - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_discovery_methods.#", "0"),
				),
			},
		},
	})
}

const testAccClientExpressAppConfig = `
resource "auth0_client" "my_client" {
  name                          = "Acceptance Test - Express App - {{.testName}}"
  app_type                      = "express_configuration"
  organization_require_behavior = "post_login_prompt"
}
resource "auth0_client_credentials" "client_creds" {
  client_id             = auth0_client.my_client.id
  authentication_method = "private_key_jwt"

  private_key_jwt {
    credentials {
      name            = "Test Credential - {{.testName}}"
      credential_type = "public_key"
      pem             = <<-EOT
        -----BEGIN PUBLIC KEY-----
        MIICIjANBgkqhkiG9w0BAQEFAAOCAg8AMIICCgKCAgEAua6LXMfgDE/tDdkOL1Oe
        3oWUwg1r4dSTg9L7RCcI5hItUzmkVofHtWN0H4CH2lm2ANmaJUsnhzctYowYW2+R
        tHvU9afTmtbdhpy993972hUqZSYLsE3iGziphYkOKVsqq38+VRH3TNg93zSLoRao
        JnTTkMXseVqiyqYRmFN8+gQQoEclHSGPUWQG5XMZ+hhuXeFyo+Yw/qbZWca/6/2I
        3rsca9jXR1alhxhHrXrg8N4Dm3gBgGbmiht6YYYT2Tyl1OqB9+iOI/9D7dfoCF6X
        AWJXRE454cmC8k8oucpjZVpflA+ocKshwPDR6YTLQYbXYiaWxEoaz0QGUErNQBnG
        I+sr9jDY3ua/s6HF6h0qyi/HVZH4wx+m4CtOfJoYTjrGBbaRszzUxhtSN2/MhXDu
        +a35q9/2zcu/3fjkkfVvGUt+NyyiYOKQ9vsJC1g/xxdUWtowjNwjfZE2zcG4usi8
        r38Bp0lmiipAsMLduZM/D5dFXkRdWCBNDfULmmg/4nv2wwjbjQuLemAMh7mmrztW
        i/85WMnjKQZT8NqS43pmgyIzg1gK1neMqdS90YmQ/PvJ36qALxCs245w1JpN9BAL
        JbwxCg/dbmKT7PalfWrksx9hGcJxtGqebldaOpw+5GVIPxxtC1C0gVr9BKeiDS3f
        aibASY5pIRiKENmbZELDtucCAwEAAQ==
        -----END PUBLIC KEY-----
      EOT
    }
  }
}
`

func TestAccClientExpressApp(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientExpressAppConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - Express App - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "express_configuration"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "organization_require_behavior", "post_login_prompt"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_client_credentials.client_creds", "private_key_jwt.0.credentials.*", map[string]string{
						"credential_type": "public_key",
					}),
				),
			},
		},
	})
}

const testAccClientExpressConfigurationConfig = `
resource "auth0_client" "oin_source" {
  name     = "OIN Express Config Client - {{.testName}}"
  app_type = "express_configuration"
}

resource "auth0_user_attribute_profile" "profile" {

  name = "Acceptance Test - User Attribute Profile - {{.testName}}"

  user_id {
    oidc_mapping = "sub"
    saml_mapping = ["urn:oid:0.9.2342.19200300.100.1.1"]
    scim_mapping = "userName"
  }

  user_attributes {
    name             = "email"
    description      = "User's email address"
    label            = "Email"
    profile_required = true
    auth0_mapping    = "email"

    oidc_mapping {
      mapping      = "email"
      display_name = "Email Address"
    }

    saml_mapping = ["http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"]
    scim_mapping = "emails[primary eq true].value"
  }
}

resource "auth0_client" "my_client" {
  depends_on = [auth0_client.oin_source,auth0_user_attribute_profile.profile]
  name     = "Acceptance Test - Main Client - {{.testName}}"
  app_type = "regular_web"

  express_configuration {
    okta_oin_client_id          = auth0_client.oin_source.id
    connection_profile_id       = "cop_1cu7hYRotxr9BYXXwLH14g"
    initiate_login_uri_template = "https://example.com/login?org={organization_name}"
    admin_login_domain          = "admin.example.com"
    enable_client               = true
    enable_organization         = true
    user_attribute_profile_id   = auth0_user_attribute_profile.profile.id
  }
}
`

func TestAccClientExpressAppConfiguration(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientExpressConfigurationConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					// OIN source client.
					resource.TestCheckResourceAttrSet("auth0_client.oin_source", "client_id"),
					resource.TestCheckResourceAttr("auth0_client.oin_source", "app_type", "express_configuration"),

					// User attribute profile.
					resource.TestCheckResourceAttrSet("auth0_user_attribute_profile.profile", "id"),
					resource.TestCheckResourceAttr("auth0_user_attribute_profile.profile", "user_attributes.0.name", "email"),

					// Main app.
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "app_type", "regular_web"),

					// Express Configuration.
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.connection_profile_id", "cop_1cu7hYRotxr9BYXXwLH14g"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.initiate_login_uri_template", "https://example.com/login?org={organization_name}"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.admin_login_domain", "admin.example.com"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.enable_client", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.enable_organization", "true"),

					// The OIN client should match.
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"express_configuration.0.okta_oin_client_id",
						"auth0_client.oin_source",
						"client_id",
					),

					// The user attribute profile should match.
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"express_configuration.0.user_attribute_profile_id",
						"auth0_user_attribute_profile.profile",
						"id",
					),
				),
			},
		},
	})
}

const testAccClientOINListingURLConfigTemplate = `
resource "auth0_client" "oin_source" {
  name     = "OIN Listing URL Client - {{.testName}}"
  app_type = "express_configuration"
}

resource "auth0_user_attribute_profile" "profile" {
  name = "OIN UAP - {{.testName}}"

  user_attributes {
    name             = "email"
    description      = "User's email address"
    label            = "Email"
    profile_required = true
    auth0_mapping    = "email"
  }
}

resource "auth0_connection_profile" "profile" {
  name = "OIN COP - {{.testName}}"
}

resource "auth0_client" "my_client" {
  name     = "Acceptance Test - OIN Listing URL Client - {{.testName}}"
  app_type = "regular_web"

  express_configuration {
    okta_oin_client_id          = auth0_client.oin_source.id
    connection_profile_id       = auth0_connection_profile.profile.id
    initiate_login_uri_template = "https://example.com/login?org={organization_name}"
    admin_login_domain          = "admin.example.com"
    enable_client               = true
    enable_organization         = true
    user_attribute_profile_id   = auth0_user_attribute_profile.profile.id
%s
  }
}
`

func testAccClientOINListingURLConfig(listingURL string) string {
	listingURLLine := ""
	if listingURL != "" {
		listingURLLine = fmt.Sprintf("    okta_oin_listing_url        = %q", listingURL)
	}

	return fmt.Sprintf(testAccClientOINListingURLConfigTemplate, listingURLLine)
}

func testAccClientOINListingURLDependencyChecks() resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrSet("auth0_client.oin_source", "client_id"),
		resource.TestCheckResourceAttrSet("auth0_user_attribute_profile.profile", "id"),
		resource.TestCheckResourceAttrSet("auth0_connection_profile.profile", "id"),
		resource.TestCheckResourceAttrPair(
			"auth0_client.my_client",
			"express_configuration.0.okta_oin_client_id",
			"auth0_client.oin_source",
			"client_id",
		),
		resource.TestCheckResourceAttrPair(
			"auth0_client.my_client",
			"express_configuration.0.user_attribute_profile_id",
			"auth0_user_attribute_profile.profile",
			"id",
		),
		resource.TestCheckResourceAttrPair(
			"auth0_client.my_client",
			"express_configuration.0.connection_profile_id",
			"auth0_connection_profile.profile",
			"id",
		),
	)
}

func TestAccClientOINListingURL(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientOINListingURLConfig("https://www.okta.com/integrations/example-app"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					testAccClientOINListingURLDependencyChecks(),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.okta_oin_listing_url", "https://www.okta.com/integrations/example-app"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientOINListingURLConfig("https://www.okta.com/integrations/example-app-updated"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					testAccClientOINListingURLDependencyChecks(),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.okta_oin_listing_url", "https://www.okta.com/integrations/example-app-updated"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientOINListingURLConfig(""), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					testAccClientOINListingURLDependencyChecks(),
					resource.TestCheckResourceAttr("auth0_client.my_client", "express_configuration.0.okta_oin_listing_url", ""),
				),
			},
		},
	})
}

const testAccClientMyOrganizationConfigurationCreate = `

resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-Conn"
	organization {
		show_as_button            = "required"
		assign_membership_on_login = "optional"
	}
	connection_name_prefix_template = "template1"
	enabled_features = [
		"scim",
		"universal_logout"
	]
}

resource "auth0_user_attribute_profile" "my_uap" {
	name = "My-temp-UAP"
	user_id {
		oidc_mapping = "sub"
		saml_mapping = ["http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"]
		scim_mapping = "userName"
	}
	user_attributes {
		name             = "email"
		description      = "User's email address"
		label            = "Email"
		profile_required = true
		auth0_mapping    = "email"
		oidc_mapping {
			mapping = "email"
		}
		saml_mapping = ["http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"]
		scim_mapping = "emails[primary eq true].value"
	}
}

resource "auth0_client" "invitation_landing" {
	name               = "Acceptance Test - MyOrgConfig Landing - {{.testName}}"
	organization_usage = "allow"
}

resource "auth0_client" "my_client" {
	depends_on  = [auth0_user_attribute_profile.my_uap]
	name        = "Acceptance Test - MyOrgConfig - {{.testName}}"
	description = "Client with my_organization_configuration"

	my_organization_configuration {
		connection_profile_id        = auth0_connection_profile.my_profile.id
		user_attribute_profile_id    = auth0_user_attribute_profile.my_uap.id
		allowed_strategies           = ["pingfederate", "adfs", "waad", "google-apps", "okta", "oidc", "samlp"]
		connection_deletion_behavior = "allow"
		invitation_landing_client_id = auth0_client.invitation_landing.client_id
	}
}
`

const testAccClientMyOrganizationConfigurationUpdate = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-Conn"
	organization {
		show_as_button            = "required"
		assign_membership_on_login = "optional"
	}
	connection_name_prefix_template = "template1"
	enabled_features = [
		"scim",
		"universal_logout"
	]
}

resource "auth0_user_attribute_profile" "my_uap" {
	name = "My-temp-UAP"
	user_id {
		oidc_mapping = "sub"
		saml_mapping = ["http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"]
		scim_mapping = "userName"
	}
	user_attributes {
		name             = "email"
		description      = "User's email address"
		label            = "Email"
		profile_required = true
		auth0_mapping    = "email"
		oidc_mapping {
			mapping = "email"
		}
		saml_mapping = ["http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress"]
		scim_mapping = "emails[primary eq true].value"
	}
}

resource "auth0_client" "invitation_landing" {
	name               = "Acceptance Test - MyOrgConfig Landing - {{.testName}}"
	organization_usage = "allow"
}

resource "auth0_client" "my_client" {
	depends_on  = [auth0_user_attribute_profile.my_uap]
	name        = "Updated MyOrgConfig Client"
	description = "Client with updated my_organization_configuration."

	my_organization_configuration {
		connection_profile_id        = auth0_connection_profile.my_profile.id
		user_attribute_profile_id    = auth0_user_attribute_profile.my_uap.id
		allowed_strategies           = ["okta", "samlp", "oidc"]
		connection_deletion_behavior = "allow_if_empty"
		invitation_landing_client_id = auth0_client.invitation_landing.client_id
	}
}
`

func TestAccClientMyOrganizationConfiguration(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - MyOrgConfig - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "description", "Client with my_organization_configuration"),
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "my_organization_configuration.0.connection_profile_id"),
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"my_organization_configuration.0.user_attribute_profile_id",
						"auth0_user_attribute_profile.my_uap",
						"id",
					),
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"my_organization_configuration.0.connection_profile_id",
						"auth0_connection_profile.my_profile",
						"id",
					),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.#", "7"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.0", "pingfederate"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.1", "adfs"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.2", "waad"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.3", "google-apps"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.4", "okta"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.5", "oidc"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.6", "samlp"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.connection_deletion_behavior", "allow"),
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"my_organization_configuration.0.invitation_landing_client_id",
						"auth0_client.invitation_landing",
						"client_id",
					),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", "Updated MyOrgConfig Client"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "description", "Client with updated my_organization_configuration."),
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"my_organization_configuration.0.user_attribute_profile_id",
						"auth0_user_attribute_profile.my_uap",
						"id",
					),
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"my_organization_configuration.0.connection_profile_id",
						"auth0_connection_profile.my_profile",
						"id",
					),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.#", "3"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.0", "okta"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.1", "samlp"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.allowed_strategies.2", "oidc"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.connection_deletion_behavior", "allow_if_empty"),
					resource.TestCheckResourceAttrPair(
						"auth0_client.my_client",
						"my_organization_configuration.0.invitation_landing_client_id",
						"auth0_client.invitation_landing",
						"client_id",
					),
				),
			},
		},
	})
}

// testAccClientMyOrganizationConfigurationThirdPartyClientAccessFull sets the block with the full
// two-value allowed_values list. Connection_deletion_behavior and allowed_strategies are required by
// the API on every write to my_organization_configuration, independent of third_party_client_access
// — confirmed live: omitting them 400s with "Missing required property" even when
// third_party_client_access is otherwise valid.
const testAccClientMyOrganizationConfigurationThirdPartyClientAccessFull = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig TPCA - {{.testName}}"
	description = "Client with third_party_client_access"

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp", "okta"]
		connection_deletion_behavior = "allow"

		third_party_client_access {
			allowed_values = ["allow", "block"]
		}
	}
}
`

// testAccClientMyOrganizationConfigurationThirdPartyClientAccessSingle sets allowed_values to a
// single value, which the API accepts here (unlike auth0_connection_profile's equivalent field).
const testAccClientMyOrganizationConfigurationThirdPartyClientAccessSingle = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig TPCA - {{.testName}}"
	description = "Client with third_party_client_access (single value)"

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp", "okta"]
		connection_deletion_behavior = "allow"

		third_party_client_access {
			allowed_values = ["block"]
		}
	}
}
`

// testAccClientMyOrganizationConfigurationThirdPartyClientAccessRemoved omits third_party_client_access
// entirely. Because the block is schema `Optional` without `Computed`, removing it from config must
// produce a real diff and a clearing PATCH — not a silently-suppressed no-op — matching the
// confirmed API behavior that omitting the field from a request removes it from the GET response.
const testAccClientMyOrganizationConfigurationThirdPartyClientAccessRemoved = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig TPCA - {{.testName}}"
	description = "Client with third_party_client_access removed"

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp", "okta"]
		connection_deletion_behavior = "allow"
	}
}
`

// TestAccClientMyOrganizationConfigurationThirdPartyClientAccess covers: setting the block with the
// full allowed_values list, updating to a single-value allowed_values list (confirmed accepted,
// unlike auth0_connection_profile's cross_app_access_resource_app), and removing the block entirely
// (removal round-trip — see testAccClientMyOrganizationConfigurationThirdPartyClientAccessRemoved).
// Requires the `my_orgs_third_party_client_support` tenant flag to be enabled.
func TestAccClientMyOrganizationConfigurationThirdPartyClientAccess(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationThirdPartyClientAccessFull, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.default_value", "block"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.allowed_values.#", "2"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationThirdPartyClientAccessSingle, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.default_value", "block"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.allowed_values.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.allowed_values.0", "block"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationThirdPartyClientAccessRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.#", "0"),
				),
			},
		},
	})
}

// testAccClientMyOrganizationConfigurationThirdPartyClientAccessOmitted sets the block with
// allowed_values omitted, which must be rejected client-side before any API call is made.
const testAccClientMyOrganizationConfigurationThirdPartyClientAccessOmitted = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig TPCA - {{.testName}}"
	description = "Client with third_party_client_access (omitted allowed_values)"

	my_organization_configuration {
		third_party_client_access {
		}
	}
}
`

// TestAccClientMyOrganizationConfigurationThirdPartyClientAccessOmittedAllowedValues covers the
// client-side rejection of a third_party_client_access block with allowed_values empty/unset.
// Allowed_values is schema `Required` (with `MinItems: 1`), so this is caught by Terraform's own
// config validation before any plan/apply, never mind an API call — no HTTP recording needed.
func TestAccClientMyOrganizationConfigurationThirdPartyClientAccessOmittedAllowedValues(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccClientMyOrganizationConfigurationThirdPartyClientAccessOmitted, t.Name()),
				ExpectError: regexp.MustCompile(`(?i)"allowed_values" is required`),
			},
		},
	})
}

// testAccClientMyOrganizationConfigurationThirdPartyClientAccessInvalidDefault attempts to set
// default_value directly. Default_value is modeled as computed-only (Constraint 4: the API
// unconditionally rejects any value other than "block", so the provider never exposes it as
// user-settable) — Terraform rejects this at schema-validation time, before any plan/apply.
const testAccClientMyOrganizationConfigurationThirdPartyClientAccessInvalidDefault = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig TPCA - {{.testName}}"
	description = "Client with an invalid default_value"

	my_organization_configuration {
		third_party_client_access {
			default_value  = "allow"
			allowed_values = ["allow", "block"]
		}
	}
}
`

// TestAccClientMyOrganizationConfigurationThirdPartyClientAccessInvalidDefault covers the documented
// 400 case of default_value != "block". Because default_value is computed-only in this provider's
// schema, the rejection happens even earlier than a CustomizeDiff — Terraform refuses to parse the
// config at all, so this never reaches the API either.
func TestAccClientMyOrganizationConfigurationThirdPartyClientAccessInvalidDefault(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccClientMyOrganizationConfigurationThirdPartyClientAccessInvalidDefault, t.Name()),
				ExpectError: regexp.MustCompile(`(?i)default_value`),
			},
		},
	})
}

// testAccClientMyOrganizationConfigurationWholeBlockDisciplineBase omits third_party_client_access.
// Allowed_strategies is required by the API on every write to my_organization_configuration,
// independent of third_party_client_access — confirmed live.
const testAccClientMyOrganizationConfigurationWholeBlockDisciplineBase = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig Discipline - {{.testName}}"
	description = "Client for whole-block-PATCH discipline check"

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp", "okta"]
		connection_deletion_behavior = "allow"
	}
}
`

// testAccClientMyOrganizationConfigurationWholeBlockDisciplineAdded adds third_party_client_access
// without changing connection_deletion_behavior, confirming the new field doesn't regress the
// existing one on a full-block PATCH.
const testAccClientMyOrganizationConfigurationWholeBlockDisciplineAdded = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig Discipline - {{.testName}}"
	description = "Client for whole-block-PATCH discipline check"

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp", "okta"]
		connection_deletion_behavior = "allow"

		third_party_client_access {
			allowed_values = ["block"]
		}
	}
}
`

// testAccClientMyOrganizationConfigurationWholeBlockDisciplineChanged changes
// connection_deletion_behavior while third_party_client_access stays set, confirming the existing
// field doesn't regress the new one.
const testAccClientMyOrganizationConfigurationWholeBlockDisciplineChanged = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MyOrgConfig Discipline - {{.testName}}"
	description = "Client for whole-block-PATCH discipline check"

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp", "okta"]
		connection_deletion_behavior = "allow_if_empty"

		third_party_client_access {
			allowed_values = ["block"]
		}
	}
}
`

// TestAccClientMyOrganizationConfigurationWholeBlockDiscipline confirms Constraint 6:
// my_organization_configuration is full-replace on PATCH, so the auth0_client Update path must
// always send the complete block. Adding third_party_client_access must not drop
// connection_deletion_behavior, and later changing connection_deletion_behavior must not drop
// third_party_client_access.
func TestAccClientMyOrganizationConfigurationWholeBlockDiscipline(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationWholeBlockDisciplineBase, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.connection_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationWholeBlockDisciplineAdded, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.connection_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.allowed_values.#", "1"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMyOrganizationConfigurationWholeBlockDisciplineChanged, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.connection_deletion_behavior", "allow_if_empty"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.third_party_client_access.0.allowed_values.#", "1"),
				),
			},
		},
	})
}

const testAccClientThirdPartySecurityModeCreate = `
resource "auth0_client" "my_client" {
	name                      = "Acceptance Test - 3P Client - {{.testName}}"
	is_first_party            = false
	app_type                  = "regular_web"
	third_party_security_mode = "strict"
	redirection_policy        = "open_redirect_protection"
	callbacks                 = ["https://example.com/callback"]
}
`

const testAccClientThirdPartySecurityModeUpdate = `
resource "auth0_client" "my_client" {
	name                      = "Acceptance Test - 3P Client - {{.testName}}"
	is_first_party            = false
	app_type                  = "regular_web"
	third_party_security_mode = "strict"
	redirection_policy        = "allow_always"
	callbacks                 = ["https://example.com/callback"]
}
`

func TestAccClient_ThirdPartySecurityMode(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientThirdPartySecurityModeCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "is_first_party", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "third_party_security_mode", "strict"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "redirection_policy", "open_redirect_protection"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientThirdPartySecurityModeUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "third_party_security_mode", "strict"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "redirection_policy", "allow_always"),
				),
			},
		},
	})
}

const testAccCreateClientWithFedCMLogin = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - FedCM Login - {{.testName}}"
	fedcm_login {
		google {
			is_enabled = true
		}
	}
}
`

const testAccUpdateClientWithFedCMLoginFalse = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - FedCM Login - {{.testName}}"
	fedcm_login {
		google {
			is_enabled = false
		}
	}
}
`

const testAccUpdateClientWithFedCMLoginTrue = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - FedCM Login - {{.testName}}"
	fedcm_login {
		google {
			is_enabled = true
		}
	}
}
`

const testAccUpdateClientRemoveFedCMLogin = `
resource "auth0_client" "my_client" {
	name = "Acceptance Test - FedCM Login - {{.testName}}"
}
`

func TestAccClientFedCMLogin(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithFedCMLogin, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - FedCM Login - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.0.google.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.0.google.0.is_enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithFedCMLoginFalse, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.0.google.0.is_enabled", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithFedCMLoginTrue, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.0.google.0.is_enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientRemoveFedCMLogin, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "fedcm_login.#", "0"),
				),
			},
		},
	})
}

const testAccCreateClientWithGoogleAccountLinking = `
resource "auth0_client" "my_client" {
  name            = "Acceptance Test - Google Account Linking - {{.testName}}"
  app_type        = "regular_web"
  is_first_party  = true
  oidc_conformant = true

  google_account_linking {
    allow_streamlined_linking = true
  }
}
`

const testAccUpdateClientWithGoogleAccountLinkingFalse = `
resource "auth0_client" "my_client" {
  name            = "Acceptance Test - Google Account Linking - {{.testName}}"
  app_type        = "regular_web"
  is_first_party  = true
  oidc_conformant = true

  google_account_linking {
    allow_streamlined_linking = false
  }
}
`

const testAccUpdateClientWithGoogleAccountLinkingUnrelated = `
resource "auth0_client" "my_client" {
  name            = "Acceptance Test - Google Account Linking - {{.testName}}"
  description     = "Unrelated update"
  app_type        = "regular_web"
  is_first_party  = true
  oidc_conformant = true

  google_account_linking {
    allow_streamlined_linking = true
  }
}
`

const testAccUpdateClientRemoveGoogleAccountLinking = `
resource "auth0_client" "my_client" {
  name            = "Acceptance Test - Google Account Linking - {{.testName}}"
  description     = "Unrelated update"
  app_type        = "regular_web"
  is_first_party  = true
  oidc_conformant = true
}
`

const testAccClientGoogleAccountLinkingDataSource = `
data "auth0_client" "test" {
  depends_on = [auth0_client.my_client]

  client_id          = auth0_client.my_client.client_id
  hide_client_secret = true
}
`

func TestAccClientGoogleAccountLinking(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithGoogleAccountLinking+testAccClientGoogleAccountLinkingDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.0.allow_streamlined_linking", "true"),
					resource.TestCheckResourceAttr("data.auth0_client.test", "google_account_linking.0.allow_streamlined_linking", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithGoogleAccountLinkingFalse+testAccClientGoogleAccountLinkingDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.0.allow_streamlined_linking", "false"),
					resource.TestCheckResourceAttr("data.auth0_client.test", "google_account_linking.0.allow_streamlined_linking", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccCreateClientWithGoogleAccountLinking+testAccClientGoogleAccountLinkingDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.0.allow_streamlined_linking", "true"),
					resource.TestCheckResourceAttr("data.auth0_client.test", "google_account_linking.0.allow_streamlined_linking", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithGoogleAccountLinkingUnrelated+testAccClientGoogleAccountLinkingDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "description", "Unrelated update"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.0.allow_streamlined_linking", "true"),
				),
			},
			{
				ResourceName:      "auth0_client.my_client",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientRemoveGoogleAccountLinking+testAccClientGoogleAccountLinkingDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "google_account_linking.#", "0"),
					resource.TestCheckResourceAttr("data.auth0_client.test", "google_account_linking.#", "0"),
				),
			},
		},
	})
}

const testAccCreateClientWithIdentityAssertionAuthorizationGrant = `
resource "auth0_client" "my_client" {
	name            = "Acceptance Test - ID JAG - {{.testName}}"
	app_type        = "regular_web"
	oidc_conformant = true
	identity_assertion_authorization_grant {
		active = true
	}
}
`

const testAccUpdateClientWithIdentityAssertionAuthorizationGrantFalse = `
resource "auth0_client" "my_client" {
	name            = "Acceptance Test - ID JAG - {{.testName}}"
	app_type        = "regular_web"
	oidc_conformant = true
	identity_assertion_authorization_grant {
		active = false
	}
}
`

const testAccClientWithoutIdentityAssertionAuthorizationGrant = `
resource "auth0_client" "my_client" {
	name            = "Acceptance Test - ID JAG - {{.testName}}"
	app_type        = "regular_web"
	oidc_conformant = true
}
`

func TestAccClientIdentityAssertionAuthorizationGrant(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccCreateClientWithIdentityAssertionAuthorizationGrant, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "name", fmt.Sprintf("Acceptance Test - ID JAG - %s", t.Name())),
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.0.active", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccUpdateClientWithIdentityAssertionAuthorizationGrantFalse, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.0.active", "false"),
				),
			},
			{
				// Re-enable to exercise toggling active back on before testing removal.
				Config: acctest.ParseTestName(testAccCreateClientWithIdentityAssertionAuthorizationGrant, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.0.active", "true"),
				),
			},
			{
				// Dropping the block from config actively removes it via a raw PATCH
				// ({"identity_assertion_authorization_grant": null}) issued by fetchNullableFields.
				Config: acctest.ParseTestName(testAccClientWithoutIdentityAssertionAuthorizationGrant, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "identity_assertion_authorization_grant.#", "0"),
				),
			},
		},
	})
}

const testAccClientB2BCreate = `
resource "auth0_client" "b2b" {
	name = "Acceptance Test - B2B Integration - {{.testName}}"

	b2b_integration_configuration {
		integration_type = "third_party"
	}
}
`

const testAccClientB2BUpdateContent = `
resource "auth0_client" "b2b" {
	name = "Acceptance Test - B2B Integration - {{.testName}}"

	b2b_integration_configuration {
		integration_type = "application"
	}
}
`

const testAccClientB2BRemoved = `
resource "auth0_client" "b2b" {
	name = "Acceptance Test - B2B Integration - {{.testName}}"
}
`

func TestAccClientB2BIntegrationConfiguration(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientB2BCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("auth0_client.b2b", "client_id"),
					resource.TestCheckResourceAttr("auth0_client.b2b", "b2b_integration_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.b2b", "b2b_integration_configuration.0.integration_type", "third_party"),
					// The Management API applies RFC-0040 server defaults when the block is present,
					// including organization_discovery_methods = ["email", "organization_name"].
					resource.TestCheckResourceAttr("auth0_client.b2b", "organization_discovery_methods.#", "2"),
				),
			},
			{
				// Content is PATCHable in place: integration_type changes without recreation.
				Config: acctest.ParseTestName(testAccClientB2BUpdateContent, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.b2b", "b2b_integration_configuration.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.b2b", "b2b_integration_configuration.0.integration_type", "application"),
				),
			},
			{
				ResourceName:      "auth0_client.b2b",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the block forces recreation (the API rejects clearing it via PATCH);
				// the recreated client no longer carries the object.
				Config: acctest.ParseTestName(testAccClientB2BRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.b2b", "b2b_integration_configuration.#", "0"),
				),
			},
		},
	})
}

// sso_profiles holds real self-service profile ids (the API rejects arbitrary strings),
// so the test provisions auth0_self_service_profile resources and references their ids.
const testAccClientB2BWithSSOProfilesCreate = `
resource "auth0_self_service_profile" "sso_one" {
	name               = "b2b-sso-one-{{.testName}}"
	allowed_strategies = ["oidc"]
	user_attributes {
		name        = "email"
		description = "email attribute"
		is_optional = true
	}
}

resource "auth0_client" "b2b_sso" {
	name = "Acceptance Test - B2B SSO Profiles - {{.testName}}"

	b2b_integration_configuration {
		integration_type = "third_party"
		sso_profiles     = [auth0_self_service_profile.sso_one.id]
	}
}
`

const testAccClientB2BWithSSOProfilesUpdate = `
resource "auth0_self_service_profile" "sso_one" {
	name               = "b2b-sso-one-{{.testName}}"
	allowed_strategies = ["oidc"]
	user_attributes {
		name        = "email"
		description = "email attribute"
		is_optional = true
	}
}

resource "auth0_self_service_profile" "sso_two" {
	name               = "b2b-sso-two-{{.testName}}"
	allowed_strategies = ["oidc"]
	user_attributes {
		name        = "email"
		description = "email attribute"
		is_optional = true
	}
}

resource "auth0_client" "b2b_sso" {
	name = "Acceptance Test - B2B SSO Profiles - {{.testName}}"

	b2b_integration_configuration {
		integration_type = "third_party"
		sso_profiles     = [auth0_self_service_profile.sso_two.id]
	}
}
`

func TestAccClientB2BIntegrationConfigurationWithSSOProfiles(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientB2BWithSSOProfilesCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.b2b_sso", "b2b_integration_configuration.0.integration_type", "third_party"),
					resource.TestCheckResourceAttr("auth0_client.b2b_sso", "b2b_integration_configuration.0.sso_profiles.#", "1"),
					resource.TestCheckResourceAttrPair(
						"auth0_client.b2b_sso", "b2b_integration_configuration.0.sso_profiles.0",
						"auth0_self_service_profile.sso_one", "id"),
				),
			},
			{
				// The sso_profiles is updated in place (content PATCH, no recreation).
				// The API caps the list at one entry, so the update swaps the single profile rather than adding.
				Config: acctest.ParseTestName(testAccClientB2BWithSSOProfilesUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.b2b_sso", "b2b_integration_configuration.0.sso_profiles.#", "1"),
					resource.TestCheckResourceAttrPair(
						"auth0_client.b2b_sso", "b2b_integration_configuration.0.sso_profiles.0",
						"auth0_self_service_profile.sso_two", "id"),
				),
			},
		},
	})
}

const testAccClientAnonymousSessionsActive = `
resource "auth0_client" "my_client" {
	name            = "Acceptance Test - Anonymous Sessions - {{.testName}}"
	app_type        = "non_interactive"
	oidc_conformant = true

	anonymous_sessions {
		active = true
	}
}
`

const testAccClientAnonymousSessionsInactive = `
resource "auth0_client" "my_client" {
	name            = "Acceptance Test - Anonymous Sessions - {{.testName}}"
	app_type        = "non_interactive"
	oidc_conformant = true

	anonymous_sessions {
		active = false
	}
}
`

const testAccClientAnonymousSessionsRemoved = `
resource "auth0_client" "my_client" {
	name            = "Acceptance Test - Anonymous Sessions - {{.testName}}"
	app_type        = "non_interactive"
	oidc_conformant = true
}
`

func TestAccClientAnonymousSessions(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientAnonymousSessionsActive, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "oidc_conformant", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "anonymous_sessions.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "anonymous_sessions.0.active", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientAnonymousSessionsInactive, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "anonymous_sessions.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "anonymous_sessions.0.active", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientAnonymousSessionsRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "anonymous_sessions.#", "0"),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccClientAnonymousSessionsRemoved, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

// testAccClientMemberManagementCreate and related fixtures set enforce_permission_ceiling and
// enforce_self_assignment_restriction. The API requires connection_deletion_behavior and
// allowed_strategies on every write to my_organization_configuration — confirmed live.
const testAccClientMemberManagementCreate = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MemberMgmt - {{.testName}}"
	description = "Client for member management EA test."

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp"]
		connection_deletion_behavior = "allow"

		enforce_permission_ceiling          = false
		enforce_self_assignment_restriction = false
	}
}
`

const testAccClientMemberManagementUpdate = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MemberMgmt - {{.testName}}"
	description = "Client for member management EA test updated."

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp"]
		connection_deletion_behavior = "allow"

		enforce_permission_ceiling          = true
		enforce_self_assignment_restriction = true
	}
}
`

const testAccClientMemberManagementReset = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MemberMgmt - {{.testName}}"
	description = "Client for member management EA test reset."

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp"]
		connection_deletion_behavior = "allow"

		enforce_permission_ceiling          = false
		enforce_self_assignment_restriction = false
	}
}
`

const testAccClientMemberManagementOmit = `
resource "auth0_client" "my_client" {
	name        = "Acceptance Test - MemberMgmt - {{.testName}}"
	description = "Client for member management EA test omit."

	my_organization_configuration {
		allowed_strategies           = ["oidc", "samlp"]
		connection_deletion_behavior = "allow"
	}
}
`

func TestAccClientMyOrganizationConfigurationMemberManagement(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientMemberManagementCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_permission_ceiling", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_self_assignment_restriction", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMemberManagementUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_permission_ceiling", "true"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_self_assignment_restriction", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMemberManagementReset, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_permission_ceiling", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_self_assignment_restriction", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccClientMemberManagementOmit, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_permission_ceiling", "false"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "my_organization_configuration.0.enforce_self_assignment_restriction", "false"),
				),
			},
		},
	})
}

const testAccClientWorkloadFederationCreate = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	issuer   = "https://issuer.example.com/{{.testName}}"
	jwks_uri = "https://auth0.auth0.com/.well-known/jwks.json"
}

resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Workload Federation - {{.testName}}"
	app_type = "non_interactive"

	client_authentication_methods {
		workload_federation {
			issuer_id = auth0_workload_identity_issuer.my_issuer.id

			rules {
				claim   = "subject"
				pattern = "repo:my-org/*"
			}
		}
	}
}

data "auth0_client" "my_client" {
	client_id = auth0_client.my_client.client_id
}
`

const testAccClientWorkloadFederationUpdate = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	issuer   = "https://issuer.example.com/{{.testName}}"
	jwks_uri = "https://auth0.auth0.com/.well-known/jwks.json"

	mappings {
		source_claim = "sub"
		target_claim = "subject"
	}

	mappings {
		source_claim = "repository"
		target_claim = "repo"
	}
}

resource "auth0_client" "my_client" {
	name     = "Acceptance Test - Workload Federation - {{.testName}}"
	app_type = "non_interactive"

	client_authentication_methods {
		workload_federation {
			issuer_id = auth0_workload_identity_issuer.my_issuer.id

			rules {
				claim   = "subject"
				pattern = "repo:my-org/*"
			}

			rules {
				claim   = "repo"
				pattern = "my-org/my-repo"
			}
		}
	}
}
`

const testAccClientWorkloadFederationRemoved = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	issuer   = "https://issuer.example.com/{{.testName}}"
	jwks_uri = "https://auth0.auth0.com/.well-known/jwks.json"

	mappings {
		source_claim = "sub"
		target_claim = "subject"
	}

	mappings {
		source_claim = "repository"
		target_claim = "repo"
	}
}

resource "auth0_client" "my_client" {
	name = "Acceptance Test - Workload Federation - {{.testName}}"
}
`

func TestAccClientWorkloadFederation(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccClientWorkloadFederationCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("auth0_client.my_client", "client_id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.#", "1"),
					resource.TestCheckResourceAttrPair("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.issuer_id", "auth0_workload_identity_issuer.my_issuer", "id"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.rules.#", "1"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.rules.0.claim", "subject"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.rules.0.pattern", "repo:my-org/*"),
					resource.TestCheckResourceAttr("data.auth0_client.my_client", "client_authentication_methods.#", "1"),
				),
			},
			{
				// The rules change in place, without a new client.
				Config: acctest.ParseTestName(testAccClientWorkloadFederationUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.rules.#", "2"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.rules.1.claim", "repo"),
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.0.workload_federation.0.rules.1.pattern", "my-org/my-repo"),
				),
			},
			{
				ResourceName:      "auth0_client.my_client",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the block forces recreation, because Auth0 sets the method only when the client is created.
				Config: acctest.ParseTestName(testAccClientWorkloadFederationRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_client.my_client", "client_authentication_methods.#", "0"),
				),
			},
		},
	})
}
