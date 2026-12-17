package connection_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

func TestAccConnectionProfiles(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("auth0_connection_profile.my_profile", "id"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "name", fmt.Sprintf("Test-Profile-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "organization.0.show_as_button", "required"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "organization.0.assign_membership_on_login", "optional"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "connection_name_prefix_template", "template1"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "enabled_features.#", "2"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionProfileConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "name", fmt.Sprintf("Test-Profile-Updated-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "organization.0.show_as_button", "optional"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "organization.0.assign_membership_on_login", "required"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "connection_name_prefix_template", "template2"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "enabled_features.#", "1"),
				),
			},
		},
	})
}

func TestAccConnectionProfileDataSource(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileDataSourceConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.auth0_connection_profile.my_profile_ds", "id"),
					resource.TestCheckResourceAttr("data.auth0_connection_profile.my_profile_ds", "name", fmt.Sprintf("Test-Profile-%s", t.Name())),
					resource.TestCheckResourceAttr("data.auth0_connection_profile.my_profile_ds", "organization.0.show_as_button", "optional"),
					resource.TestCheckResourceAttr("data.auth0_connection_profile.my_profile_ds", "organization.0.assign_membership_on_login", "required"),
					resource.TestCheckResourceAttr("data.auth0_connection_profile.my_profile_ds", "connection_name_prefix_template", "template1"),
					resource.TestCheckResourceAttr("data.auth0_connection_profile.my_profile_ds", "enabled_features.#", "2"),
				),
			},
		},
	})
}

const testAccConnectionProfileConfig = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-{{.testName}}"

	organization {
		show_as_button            = "required"
		assign_membership_on_login = "optional"
	}

	connection_name_prefix_template = "template1"

	enabled_features = [
		"scim",
		"universal_logout"
	]

	connection_config {
	}
}
`

const testAccConnectionProfileConfigUpdate = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-Updated-{{.testName}}"

	organization {
		show_as_button            = "optional"
		assign_membership_on_login = "required"
	}

	connection_name_prefix_template = "template2"

	enabled_features = [
		"scim"
	]

	connection_config {
	}
}
`

const testAccConnectionProfileDataSourceConfig = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-{{.testName}}"

	organization {
		show_as_button            = "optional"
		assign_membership_on_login = "required"
	}

	connection_name_prefix_template = "template1"

	enabled_features = [
		"scim",
		"universal_logout"
	]

	connection_config {
	}
}

data "auth0_connection_profile" "my_profile_ds" {
	id = auth0_connection_profile.my_profile.id
}
`

// TestAccConnectionProfileXAA covers: create with a full status descriptor, update omitting
// allowed_values (removal round-trip), and update toggling the whole block off and back on.
// Requires the `my_orgs_cross_app_access_resource_app` tenant flag to be enabled.
func TestAccConnectionProfileXAA(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// Create with a full status descriptor.
				Config: acctest.ParseTestName(testAccConnectionProfileXAAFull, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.default_value", "enabled"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.allowed_values.#", "2"),
				),
			},
			{
				// Update: omit allowed_values (removal round-trip), keep default_value.
				Config: acctest.ParseTestName(testAccConnectionProfileXAANoAllowed, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.default_value", "enabled"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.allowed_values.#", "0"),
				),
			},
			{
				// Update: toggle the whole block off.
				Config: acctest.ParseTestName(testAccConnectionProfileXAAToggleOff, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.#", "0"),
				),
			},
			{
				// Update: toggle the whole block back on.
				Config: acctest.ParseTestName(testAccConnectionProfileXAAFull, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.default_value", "enabled"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.allowed_values.#", "2"),
				),
			},
		},
	})
}

// TestAccConnectionProfileXAANoAllowed covers create with allowed_values omitted from the start.
func TestAccConnectionProfileXAANoAllowed(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileXAANoAllowed, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.default_value", "enabled"),
					resource.TestCheckResourceAttr("auth0_connection_profile.my_profile", "cross_app_access_resource_app.0.status.0.allowed_values.#", "0"),
				),
			},
		},
	})
}

// TestAccConnectionProfileXAAInvalid covers the documented 400 case of a partial allowed_values
// list. This is caught by CustomizeDiff at plan time, before any API call is made, so it does not
// need an HTTP recording.
//
// The other documented 400 case (default_value not a member of allowed_values) is unreachable
// through this provider: CustomizeDiff already forces allowed_values, when non-empty, to be the
// full two-value enum, so any valid default_value is trivially a member.
func TestAccConnectionProfileXAAInvalid(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccConnectionProfileXAAShortAllowed, t.Name()),
				ExpectError: regexp.MustCompile("allowed_values must contain exactly"),
			},
		},
	})
}

const testAccConnectionProfileXAAFull = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-{{.testName}}"

	connection_name_prefix_template = "template1"

	connection_config {
	}

	cross_app_access_resource_app {
		status {
			default_value  = "enabled"
			allowed_values = ["enabled", "disabled"]
		}
	}
}
`

const testAccConnectionProfileXAAToggleOff = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-{{.testName}}"

	connection_name_prefix_template = "template1"

	connection_config {
	}
}
`

const testAccConnectionProfileXAANoAllowed = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-{{.testName}}"

	connection_name_prefix_template = "template1"

	connection_config {
	}

	cross_app_access_resource_app {
		status {
			default_value = "enabled"
		}
	}
}
`

const testAccConnectionProfileXAAShortAllowed = `
resource "auth0_connection_profile" "my_profile" {
	name = "Test-Profile-{{.testName}}"

	connection_name_prefix_template = "template1"

	connection_config {
	}

	cross_app_access_resource_app {
		status {
			default_value  = "enabled"
			allowed_values = ["enabled"]
		}
	}
}
`

const testAccConnectionProfileProvisioningCreate = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	enabled_features = ["scim", "universal_logout", "directory_sync"]

	provisioning {
		scim {
			tokens {
				scopes             = ["get:users", "post:users"]
				default_expiry     = 900
				max_allowed_expiry = 3600
			}
		}

		google_workspace {
			sync_users = true
		}
	}

	domain_aliases_config {
		domain_verification = "required"
	}
}
`

const testAccConnectionProfileProvisioningUpdate = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	enabled_features = ["scim", "universal_logout", "directory_sync"]

	provisioning {
		scim {
			tokens {
				scopes         = ["get:users", "patch:users", "delete:users"]
				default_expiry = 1800
			}
		}
	}

	domain_aliases_config {
		domain_verification = "none"
	}
}
`

const testAccConnectionProfileProvisioningRemoveDomainAliases = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	enabled_features = ["scim", "universal_logout", "directory_sync"]

	provisioning {
		scim {
			tokens {
				scopes         = ["get:users", "patch:users", "delete:users"]
				default_expiry = 1800
			}
		}
	}
}
`

const testAccConnectionProfileProvisioningRemoveProvisioning = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	enabled_features = ["scim", "universal_logout", "directory_sync"]
}
`

// TestAccConnectionProfileProvisioning covers create with provisioning and domain_aliases_config,
// an update that changes the scopes and expiries and removes google_workspace, and the removal of
// each block. The tenant needs access to the domain_aliases_config argument (EA only).
func TestAccConnectionProfileProvisioning(t *testing.T) {
	const resourceName = "auth0_connection_profile.my_profile"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileProvisioningCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "enabled_features.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "enabled_features.*", "directory_sync"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.*", "get:users"),
					resource.TestCheckTypeSetElemAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.*", "post:users"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.default_expiry", "900"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.max_allowed_expiry", "3600"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.google_workspace.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.google_workspace.0.sync_users", "true"),
					resource.TestCheckResourceAttr(resourceName, "domain_aliases_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "domain_aliases_config.0.domain_verification", "required"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Replace the scopes, change one expiry, drop the other and remove google_workspace.
				Config: acctest.ParseTestName(testAccConnectionProfileProvisioningUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.*", "patch:users"),
					resource.TestCheckTypeSetElemAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.*", "delete:users"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.default_expiry", "1800"),
					// An expiry that is not set is 0 in the state.
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.max_allowed_expiry", "0"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.google_workspace.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "domain_aliases_config.0.domain_verification", "none"),
				),
			},
			{
				// Removing domain_aliases_config removes the setting.
				Config: acctest.ParseTestName(testAccConnectionProfileProvisioningRemoveDomainAliases, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "domain_aliases_config.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.#", "3"),
				),
			},
			{
				// Removing provisioning keeps the remote value, because the block is computed.
				Config: acctest.ParseTestName(testAccConnectionProfileProvisioningRemoveProvisioning, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "provisioning.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "domain_aliases_config.#", "0"),
				),
			},
		},
	})
}

const testAccConnectionProfileDefaults = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"
}
`

// The configuration that is generated for the imported profile above. An expiry that the API does not
// return is 0 in the state, so the generated configuration holds 0.
const testAccConnectionProfileDefaultsGenerated = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	provisioning {
		scim {
			tokens {
				scopes             = ["get:users", "post:users", "patch:users", "delete:users", "put:users"]
				default_expiry     = 0
				max_allowed_expiry = 0
			}
		}
	}
}
`

// TestAccConnectionProfileDefaults covers the values that the API sets for a profile that only has a name.
func TestAccConnectionProfileDefaults(t *testing.T) {
	const resourceName = "auth0_connection_profile.my_profile"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileDefaults, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "enabled_features.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "enabled_features.*", "scim"),
					resource.TestCheckTypeSetElemAttr(resourceName, "enabled_features.*", "universal_logout"),
					resource.TestCheckTypeSetElemAttr(resourceName, "enabled_features.*", "directory_sync"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.scopes.#", "5"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.default_expiry", "0"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.0.tokens.0.max_allowed_expiry", "0"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.google_workspace.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "domain_aliases_config.#", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The expiries of 0 are not rejected, and they cause no change.
				Config:   acctest.ParseTestName(testAccConnectionProfileDefaultsGenerated, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

const testAccConnectionProfileOverrideProvisioningCreate = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	strategy_overrides {
		okta {
			provisioning {
				scim {
					tokens {
						scopes = ["get:users"]
					}
				}
			}
		}

		google_apps {
			provisioning {
				google_workspace {
					sync_users = true
				}
			}
		}
	}
}
`

const testAccConnectionProfileOverrideProvisioningUpdate = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	strategy_overrides {
		okta {
			provisioning {
				scim {
					tokens {
						scopes         = ["get:users", "post:users"]
						default_expiry = 900
					}
				}
			}
		}

		google_apps {
			provisioning {
				google_workspace {
					sync_users = false
				}
			}
		}
	}
}
`

const testAccConnectionProfileOverrideProvisioningRemove = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	strategy_overrides {
		okta {
			enabled_features = ["scim"]
		}

		google_apps {
			provisioning {
				google_workspace {
					sync_users = false
				}
			}
		}
	}
}
`

// TestAccConnectionProfileOverrideProvisioning covers the provisioning of strategy overrides:
// create, import, update and removal.
func TestAccConnectionProfileOverrideProvisioning(t *testing.T) {
	const resourceName = "auth0_connection_profile.my_profile"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileOverrideProvisioningCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.0.scim.0.tokens.0.scopes.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.0.google_workspace.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.google_apps.0.provisioning.0.google_workspace.0.sync_users", "true"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.google_apps.0.provisioning.0.scim.#", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: acctest.ParseTestName(testAccConnectionProfileOverrideProvisioningUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.0.scim.0.tokens.0.scopes.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.0.scim.0.tokens.0.default_expiry", "900"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.google_apps.0.provisioning.0.google_workspace.0.sync_users", "false"),
				),
			},
			{
				// Removing the provisioning of an override removes it, because the block is not computed.
				Config: acctest.ParseTestName(testAccConnectionProfileOverrideProvisioningRemove, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.enabled_features.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.google_apps.0.provisioning.0.google_workspace.0.sync_users", "false"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccConnectionProfileProvisioningDataSource = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	provisioning {
		scim {
			tokens {
				scopes         = ["get:users", "post:users"]
				default_expiry = 900
			}
		}

		google_workspace {
			sync_users = true
		}
	}

	domain_aliases_config {
		domain_verification = "optional"
	}

	strategy_overrides {
		okta {
			provisioning {
				google_workspace {
					sync_users = false
				}
			}
		}
	}
}

data "auth0_connection_profile" "my_profile_ds" {
	id = auth0_connection_profile.my_profile.id
}
`

func TestAccConnectionProfileProvisioningDataSource(t *testing.T) {
	const dataSourceName = "data.auth0_connection_profile.my_profile_ds"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileProvisioningDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "provisioning.0.scim.0.tokens.0.scopes.#", "2"),
					resource.TestCheckResourceAttr(dataSourceName, "provisioning.0.scim.0.tokens.0.default_expiry", "900"),
					resource.TestCheckResourceAttr(dataSourceName, "provisioning.0.google_workspace.0.sync_users", "true"),
					resource.TestCheckResourceAttr(dataSourceName, "domain_aliases_config.0.domain_verification", "optional"),
					resource.TestCheckResourceAttr(dataSourceName, "strategy_overrides.0.okta.0.provisioning.0.google_workspace.0.sync_users", "false"),
				),
			},
		},
	})
}

const testAccConnectionProfileEmptyProvisioning = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	provisioning {
	}

	strategy_overrides {
		okta {
			provisioning {
			}
		}
	}
}
`

const testAccConnectionProfileNoScopes = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	provisioning {
		scim {
			tokens {
				scopes = []
			}
		}
	}
}
`

const testAccConnectionProfileInvalidScope = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	provisioning {
		scim {
			tokens {
				scopes = ["read:users"]
			}
		}
	}
}
`

const testAccConnectionProfileInvalidDomainVerification = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	domain_aliases_config {
		domain_verification = "sometimes"
	}
}
`

const testAccConnectionProfileInvalidEnabledFeature = `
resource "auth0_connection_profile" "my_profile" {
	name = "{{.testName}}"

	enabled_features = ["scim", "unknown"]
}
`

// TestAccConnectionProfileEmptyProvisioning covers an empty provisioning block, which the API accepts and
// stores as an empty object, at the root and in a strategy override.
func TestAccConnectionProfileEmptyProvisioning(t *testing.T) {
	const resourceName = "auth0_connection_profile.my_profile"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionProfileEmptyProvisioning, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "provisioning.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.scim.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "provisioning.0.google_workspace.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.0.scim.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "strategy_overrides.0.okta.0.provisioning.0.google_workspace.#", "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccConnectionProfileInvalidProvisioning covers the arguments that the provider rejects at plan time.
func TestAccConnectionProfileInvalidProvisioning(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccConnectionProfileNoScopes, t.Name()),
				ExpectError: regexp.MustCompile(`requires 1 item minimum`),
			},
			{
				Config:      acctest.ParseTestName(testAccConnectionProfileInvalidScope, t.Name()),
				ExpectError: regexp.MustCompile(`expected .* to be one of`),
			},
			{
				Config:      acctest.ParseTestName(testAccConnectionProfileInvalidDomainVerification, t.Name()),
				ExpectError: regexp.MustCompile(`expected .*domain_verification to be one of`),
			},
			{
				Config:      acctest.ParseTestName(testAccConnectionProfileInvalidEnabledFeature, t.Name()),
				ExpectError: regexp.MustCompile(`expected .*enabled_features\.1 to be one of`),
			},
		},
	})
}
