package connection_test

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

func TestAccConnection(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "is_domain_connection", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "metadata.key1", "foo"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "metadata.key2", "bar"),
					resource.TestCheckNoResourceAttr("auth0_connection.my_connection", "show_as_button"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "authentication.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "authentication.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_policy", "fair"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_no_personal_info.0.enable", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_dictionary.0.enable", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_complexity_options.0.min_length", "6"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.enabled_database_customization", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.brute_force_protection", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.import_mode", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.disable_signup", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.disable_self_service_change_password", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.requires_username", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.validation.0.username.0.min", "10"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.validation.0.username.0.max", "40"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.custom_scripts.get_user", "myFunction"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.mfa.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.mfa.0.return_enroll_settings", "true"),
					resource.TestCheckResourceAttrSet("auth0_connection.my_connection", "options.0.configuration.foo"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.*", "hair_color"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.api_behavior", "required"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.signup_behavior", "allow"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.passkey_options.0.challenge_ui", "both"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.passkey_options.0.local_enrollment_enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.passkey_options.0.progressive_enrollment_enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.brute_force_protection", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.mfa.0.return_enroll_settings", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.enable_script_context", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.enabled_database_customization", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.disable_self_service_change_password", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.#", "0"),
				),
			},
		},
	})
}

const testAccConnectionConfig = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	is_domain_connection = true
	strategy = "auth0"
	metadata = {
		key1 = "foo"
		key2 = "bar"
	}
	authentication {
		active = true
	}
	options {
		strategy_version = 2
		password_policy = "fair"
		password_history {
			enable = true
			size = 5
		}
		password_no_personal_info {
			enable = true
		}
		password_dictionary {
			enable = true
			dictionary = [ "password", "admin", "1234" ]
		}
		password_complexity_options {
			min_length = 6
		}
		validation {
			username {
				min = 10
				max = 40
			}
		}
		enabled_database_customization = false
		brute_force_protection = true
		import_mode = false
		requires_username = true
		disable_signup = false
		disable_self_service_change_password = false
		custom_scripts = {
			get_user = "myFunction"
		}
		configuration = {
			foo = "bar"
		}
		mfa {
			active                 = true
			return_enroll_settings = true
		}
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
		non_persistent_attrs = ["gender","hair_color"]
		authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
		}
		passkey_options {
			challenge_ui                   = "both"
			local_enrollment_enabled       = true
			progressive_enrollment_enabled = true
		}
	}
}
`

const testAccConnectionConfigUpdate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	is_domain_connection = true
	strategy = "auth0"
	metadata = {
		key1 = "foo"
		key2 = "bar"
	}
	options {
		password_policy = "fair"
		password_history {
			enable = true
			size = 5
		}
		password_no_personal_info {
			enable = true
		}
		enable_script_context = true
		enabled_database_customization = true
		set_user_root_attributes = "on_first_login"
		brute_force_protection = false
		import_mode = false
		disable_signup = false
		disable_self_service_change_password = true
		requires_username = true
		custom_scripts = {
			get_user = "myFunction"
		}
		configuration = {
			foo = "bar"
		}
		mfa {
			active                 = true
			return_enroll_settings = false
		}
		non_persistent_attrs = []
	}
}
`

const testAccConnectionOptionAttributesTemplate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	is_domain_connection = true
	strategy = "auth0"
	options {
		precedence = ["username","email","phone_number"]
		{{.requires_username}}
		{{.validation}}
		{{.attributes}}
		{{.authentication_methods}}
		brute_force_protection = true
	}
}
`

func TestAccConnectionOptionsAttrPhoneNumber(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
			phone_number {
				identifier {
					active = true
					default_method = "password"
				}
				profile_required = true
				signup {
					status = "required"
					verification {
						active = false
					}
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = true
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "is_domain_connection", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.phone_number.0.identifier.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.phone_number.0.profile_required", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.phone_number.0.signup.0.status", "required"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.phone_number.0.signup.0.verification.0.active", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.email_otp.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.phone_otp.0.enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(`data "auth0_tenant" "test_tenant_data" {}`, t.Name()),
			},
			{
				Config: acctest.ParseTestName(`
											data "auth0_connection" "my_connection" {
											name = "Acceptance-Test-Connection-{{.testName}}"
										}`,
					t.Name()),
				ExpectError: regexp.MustCompile(" No connection found"),
			},
		},
	})
}

func TestAccConnectionOptionsAttrEmail(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
			email {
				identifier {
					active = true
					default_method = "email_otp"
				}
				profile_required = true
				verification_method = "otp"
				signup {
					status = "required"
					verification {
						active = false
					}
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = true
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = false
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "is_domain_connection", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.identifier.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.profile_required", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.verification_method", "otp"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.signup.0.status", "required"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.signup.0.verification.0.active", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.email_otp.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.phone_otp.0.enabled", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(`data "auth0_tenant" "test_tenant_data" {}`, t.Name()),
			},
			{
				Config: acctest.ParseTestName(`
											data "auth0_connection" "my_connection" {
											name = "Acceptance-Test-Connection-{{.testName}}"
										}`,
					t.Name()),
				ExpectError: regexp.MustCompile(" No connection found"),
			},
		},
	})
}

const testAccConnectionOptionAttrEmailNonUniqueTemplate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"
	options {
		enabled_database_customization = true
		custom_scripts = {
			login = "{{.loginScript}}"
		}
		attributes {
			email {
				identifier {
					active = false
				}
				profile_required = true
				verification_method = "link"
				signup {
					status = "required"
					verification {
						active = false
					}
				}
				{{.unique}}
			}
			username {
				identifier {
					active = true
				}
				profile_required = true
				signup {
					status = "required"
				}
				validation {
					min_length = 3
					max_length = 20
					allowed_types {
						email = false
						phone_number = false
					}
				}
			}
		}
	}
}
`

// TestAccConnectionOptionsAttrEmailNonUnique asserts that a connection whose email
// attribute is not unique can still be updated. The Management API reads a missing
// options.attributes.email.unique as true, so a PATCH that omits it on such a
// connection used to fail with "cannot patch unique property on email attribute",
// blocking unrelated changes like a login script update.
// See https://github.com/auth0/terraform-provider-auth0/issues/1646.
func TestAccConnectionOptionsAttrEmailNonUnique(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttrEmailNonUniqueTemplate, map[string]interface{}{
					"testName":    t.Name(),
					"unique":      "unique = false",
					"loginScript": "function login(email, password, callback) { callback(null, {}); }",
				}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.unique", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.custom_scripts.login", "function login(email, password, callback) { callback(null, {}); }"),
				),
			},
			{
				// Updating an unrelated option must not trip the unique validation.
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttrEmailNonUniqueTemplate, map[string]interface{}{
					"testName":    t.Name(),
					"unique":      "unique = false",
					"loginScript": "function login(email, password, callback) { /* updated */ callback(null, {}); }",
				}),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.unique", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.custom_scripts.login", "function login(email, password, callback) { /* updated */ callback(null, {}); }"),
				),
			},
			{
				// The API forbids changing unique, so this must fail at plan time
				// rather than produce a diff that can never be applied.
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttrEmailNonUniqueTemplate, map[string]interface{}{
					"testName":    t.Name(),
					"unique":      "unique = true",
					"loginScript": "function login(email, password, callback) { /* updated */ callback(null, {}); }",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("options.attributes.email.unique cannot be changed"),
			},
			{
				// Leaving unique out of the configuration adopts the stored value, so
				// it must neither error nor produce a diff.
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttrEmailNonUniqueTemplate, map[string]interface{}{
					"testName":    t.Name(),
					"unique":      "",
					"loginScript": "function login(email, password, callback) { /* updated */ callback(null, {}); }",
				}),
				PlanOnly: true,
			},
		},
	})
}

const testAccConnectionAddEmailAttributeTemplate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"
	options {
		brute_force_protection = true
		{{.attributes}}
	}
}
`

const testAccConnectionAddEmailAttributeBlock = `
		attributes {
			email {
				identifier {
					active = false
				}
				profile_required = true
				verification_method = "link"
				signup {
					status = "required"
					verification {
						active = false
					}
				}
				{{.unique}}
			}
			username {
				identifier {
					active = true
				}
				profile_required = true
				signup {
					status = "required"
				}
				validation {
					min_length = 3
					max_length = 20
					allowed_types {
						email = false
						phone_number = false
					}
				}
			}
		}
`

func testAccConnectionAddEmailAttributeConfig(testName, unique string, withAttributes bool) string {
	attributes := ""
	if withAttributes {
		attributes = acctest.ParseParametersInTemplate(
			testAccConnectionAddEmailAttributeBlock,
			map[string]interface{}{"unique": unique},
		)
	}

	return acctest.ParseParametersInTemplate(testAccConnectionAddEmailAttributeTemplate, map[string]interface{}{
		"testName":   testName,
		"attributes": attributes,
	})
}

// TestAccConnectionAddEmailAttributeNonUnique asserts that adding a non-unique email
// attribute to an existing connection surfaces the API's rejection. The provider now
// sends unique on every request, so the API answers with its own error instead of
// silently creating a unique attribute the configuration did not ask for.
func TestAccConnectionAddEmailAttributeNonUnique(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccConnectionAddEmailAttributeConfig(t.Name(), "", false),
			},
			{
				Config:      testAccConnectionAddEmailAttributeConfig(t.Name(), "unique = false", true),
				ExpectError: regexp.MustCompile("cannot add non-unique email attribute"),
			},
		},
	})
}

// TestAccConnectionAddEmailAttributeUnique asserts that adding a unique email
// attribute to an existing connection still works, both when unique is stated
// explicitly and when it is left to the API default.
func TestAccConnectionAddEmailAttributeUnique(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccConnectionAddEmailAttributeConfig(t.Name(), "", false),
			},
			{
				Config: testAccConnectionAddEmailAttributeConfig(t.Name(), "unique = true", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.email.0.unique", "true"),
				),
			},
			{
				Config:   testAccConnectionAddEmailAttributeConfig(t.Name(), "unique = true", true),
				PlanOnly: true,
			},
			{
				// Omitting unique adopts the stored true and must not produce a diff.
				Config:   testAccConnectionAddEmailAttributeConfig(t.Name(), "", true),
				PlanOnly: true,
			},
		},
	})
}

func TestAccConnectionOptionsAttrUserName(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
			username {
				identifier {
					active = true
					default_method = "password"
				}
				profile_required = true
				signup {
					status = "required"
				}
				validation {
					min_length = 1
					max_length = 3
					allowed_types {
						email = true
						phone_number = false
					}
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = true
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "is_domain_connection", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.identifier.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.identifier.0.default_method", "password"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.profile_required", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.signup.0.status", "required"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.validation.0.min_length", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.validation.0.max_length", "3"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.validation.0.allowed_types.0.email", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.attributes.0.username.0.validation.0.allowed_types.0.phone_number", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.email_otp.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.phone_otp.0.enabled", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(`data "auth0_tenant" "test_tenant_data" {}`, t.Name()),
			},
			{
				Config: acctest.ParseTestName(`
											data "auth0_connection" "my_connection" {
											name = "Acceptance-Test-Connection-{{.testName}}"
										}`,
					t.Name()),
				ExpectError: regexp.MustCompile(" No connection found"),
			},
		},
	})
}

func TestAccConnectionOptionsAttrUserNameNegative(t *testing.T) {
	params := map[string]interface{}{
		"requires_username": `requires_username = true`,
		"testName":          t.Name(),
		"validation":        ``,
		"attributes": `attributes {
			username {
				identifier {
					active = true
				}
				profile_required = true
				signup {
					status = "required"
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = true
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				ExpectError: regexp.MustCompile("400 Bad Request: Cannot set both options.attributes and options.requires_username"),
			},
		},
	})
}

func TestAccConnectionOptionsAttrNoActiveNegative(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
			phone_number {
				identifier {
					active = false
				}
				profile_required = true
				signup {
					status = "required"
					verification {
						active = false
					}
				}
			}
			email {
				identifier {
					active = false
				}
				profile_required = true
				signup {
					status = "required"
					verification {
						active = false
					}
				}
			}
			username {
				identifier {
					active = false
				}
				profile_required = true
				signup {
					status = "required"
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = true
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				ExpectError: regexp.MustCompile("400 Bad Request: attributes must contain one active identifier"),
			},
		},
	})
}

func TestAccConnectionOptionsAttrSetValidationNegative(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation": `validation {
			username {
				min = 1
				max =  5
			}
		}`,
		"attributes": `attributes {
			email {
				identifier {
					active = true
				}
				profile_required = true
				signup {
					status = "required"
					verification {
						active = false
					}
				}
			}
			username {
				identifier {
					active = false
				}
				profile_required = true
				signup {
					status = "required"
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = true
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				ExpectError: regexp.MustCompile("400 Bad Request: Cannot set both options.attributes and options.validation"),
			},
		},
	})
}

func TestAccConnectionOptionsAttrInactiveSignUpNegative(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
			phone_number {
				identifier {
					active = true
				}
				profile_required = true
				signup {
					status = "inactive"
					verification {
						active = false
					}
				}
			}
		}`,
		"authentication_methods": `authentication_methods {
			passkey {
				enabled = false
			}
			password {
				enabled = true
			}
			email_otp {
				enabled = true
			}
			phone_otp {
				enabled = true
			}
		}`}
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				ExpectError: regexp.MustCompile("attribute phone_number must also be required on signup"),
			},
		},
	})
}

func TestAccConnectionPasswordAuthenticationBehaviors(t *testing.T) {
	params := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
			email {
				identifier {
					active = true
				}
				profile_required = true
				signup {
					status = "required"
					verification {
						active = false
					}
				}
			}
		}`,
		"authentication_methods": `authentication_methods {

			password {
				enabled = true
				api_behavior = "required"
				signup_behavior = "allow"
			}
		}`}
	updateParams := map[string]interface{}{
		"testName":          t.Name(),
		"requires_username": `requires_username = false`,
		"validation":        ``,
		"attributes": `attributes {
						email {
							identifier {
								active = true
							}
							profile_required = true
							signup {
								status = "required"
								verification {
									active = false
								}
							}
						}
					}`,
		"authentication_methods": `authentication_methods {
						password {
							enabled = true
							api_behavior = "optional"
							signup_behavior = "block"
						}
						passkey {
							enabled = true
						}
					}`}

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.api_behavior", "required"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.signup_behavior", "allow"),
				),
			},
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, updateParams),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.api_behavior", "optional"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.signup_behavior", "block"),
				),
			},
			{
				Config: acctest.ParseParametersInTemplate(testAccConnectionOptionAttributesTemplate, params),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.api_behavior", "required"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.password.0.signup_behavior", "allow"),
				),
			},
		},
	})
}

const testAccConnectionPasskeySignupBehaviorTemplate = `
resource "auth0_connection" "my_connection" {
	name     = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"

	options {
		authentication_methods {
			passkey {
				enabled = {{.enabled}}
				{{.signup_behavior}}
			}
		}
	}
}
`

// Requires the connection_passkey_auth_signup_behavior feature flag on the tenant when recording.
func TestAccConnectionPasskeySignupBehavior(t *testing.T) {
	config := func(enabled, signupBehavior string) string {
		return acctest.ParseParametersInTemplate(testAccConnectionPasskeySignupBehaviorTemplate, map[string]interface{}{
			"testName":        t.Name(),
			"enabled":         enabled,
			"signup_behavior": signupBehavior,
		})
	}

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: config("true", `signup_behavior = "block"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.signup_behavior", "block"),
				),
			},
			{
				Config: config("true", `signup_behavior = "allow"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.signup_behavior", "allow"),
				),
			},
			{
				// With signup_behavior unset, the API derives it from enabled and the value is read back without drift.
				Config: config("false", ``),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.enabled", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.authentication_methods.0.passkey.0.signup_behavior", "block"),
				),
			},
		},
	})
}

func TestAccConnectionAD(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionADConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.ad", "name", fmt.Sprintf("Acceptance-Test-AD-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.ad", "strategy", "ad"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.domain_aliases.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.tenant_domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.use_kerberos", "false"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.strategy_version", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.ips.*", "192.168.1.2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.ips.*", "192.168.1.1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.non_persistent_attrs.*", "ethnicity"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.disable_self_service_change_password", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionADConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.ad", "name", fmt.Sprintf("Acceptance-Test-AD-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.ad", "strategy", "ad"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.domain_aliases.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.tenant_domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.use_kerberos", "false"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.ips.*", "192.168.1.2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.ips.*", "192.168.1.1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.non_persistent_attrs.*", "ethnicity"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.ad", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.ad", "options.0.disable_self_service_change_password", "true"),
				),
			},
		},
	})
}

const testAccConnectionADConfig = `
resource "auth0_connection" "ad" {
	name = "Acceptance-Test-AD-{{.testName}}"
	strategy = "ad"
	show_as_button = true
	options {
		strategy_version = 2
		disable_self_service_change_password = false
		brute_force_protection = true
		tenant_domain = "example.com"
		domain_aliases = [
			"example.com",
			"api.example.com"
		]
		ips = [ "192.168.1.1", "192.168.1.2" ]
		set_user_root_attributes = "on_each_login"
		non_persistent_attrs = ["ethnicity","gender"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionADConfigUpdate = `
resource "auth0_connection" "ad" {
	name = "Acceptance-Test-AD-{{.testName}}"
	strategy = "ad"
	show_as_button = true
	options {
		disable_self_service_change_password = true
		brute_force_protection = true
		tenant_domain = "example.com"
		domain_aliases = [
			"example.com",
			"api.example.com"
		]
		ips = [ "192.168.1.1", "192.168.1.2" ]
		set_user_root_attributes = "on_first_login"
		non_persistent_attrs = ["ethnicity","gender"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionAzureAD(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionAzureADConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "name", fmt.Sprintf("Acceptance-Test-Azure-AD-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "strategy", "waad"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.identity_api", "azure-active-directory-v1.0"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.user_id_attribute", "oid"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.tenant_domain", "example.onmicrosoft.com"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.domain", "example.onmicrosoft.com"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.domain_aliases.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.scopes.*", "basic_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.scopes.*", "ext_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.scopes.*", "ext_groups"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.should_trust_email_verified_connection", "never_set_emails_as_verified"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionADConfigUpdateSetUserRootAttributes, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "name", fmt.Sprintf("Acceptance-Test-Azure-AD-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "strategy", "waad"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.identity_api", "azure-active-directory-v1.0"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.user_id_attribute", "sub"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.tenant_domain", "example.onmicrosoft.com"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.domain", "example.onmicrosoft.com"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.domain_aliases.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.scopes.*", "basic_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.scopes.*", "ext_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.azure_ad", "options.0.scopes.*", "ext_groups"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.should_trust_email_verified_connection", "never_set_emails_as_verified"),
					resource.TestCheckResourceAttr("auth0_connection.azure_ad", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
		},
	})
}

const testAccConnectionAzureADConfig = `
resource "auth0_connection" "azure_ad" {
	name     = "Acceptance-Test-Azure-AD-{{.testName}}"
	strategy = "waad"
	show_as_button = true
	options {
		identity_api     = "azure-active-directory-v1.0"
		client_id        = "123456"
		client_secret    = "123456"
		strategy_version = 2
		tenant_domain    = "example.onmicrosoft.com"
		domain           = "example.onmicrosoft.com"
		domain_aliases = [
			"example.com",
			"api.example.com"
		]
		use_wsfed            = false
		waad_protocol        = "openid-connect"
		waad_common_endpoint = false
		user_id_attribute    = "oid"
		api_enable_users     = true
		scopes               = [
			"basic_profile",
			"ext_groups",
			"ext_profile"
		]
		set_user_root_attributes = "on_each_login"
		should_trust_email_verified_connection = "never_set_emails_as_verified"
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionADConfigUpdateSetUserRootAttributes = `
resource "auth0_connection" "azure_ad" {
	name     = "Acceptance-Test-Azure-AD-{{.testName}}"
	strategy = "waad"
	show_as_button = true
	options {
		identity_api  = "azure-active-directory-v1.0"
		client_id     = "123456"
		client_secret = "123456"
		tenant_domain = "example.onmicrosoft.com"
		domain        = "example.onmicrosoft.com"
		domain_aliases = [
			"example.com",
			"api.example.com"
		]
		use_wsfed            = false
		waad_protocol        = "openid-connect"
		waad_common_endpoint = false
		user_id_attribute    = "sub"
		api_enable_users     = true
		scopes               = [
			"basic_profile",
			"ext_groups",
			"ext_profile"
		]
		set_user_root_attributes = "on_first_login"
		should_trust_email_verified_connection = "never_set_emails_as_verified"
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionADFS(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionADFSConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.adfs", "name", fmt.Sprintf("Acceptance-Test-ADFS-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "strategy", "adfs"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.tenant_domain", "example.auth0.com"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.domain_aliases.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.domain_aliases.0", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.icon_url", "https://example.com/logo.svg"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.adfs_server", "https://raw.githubusercontent.com/auth0/terraform-provider-auth0/b5ed4fc037bcf7be0a8953033a3c3ffa1be17083/test/data/federation_metadata.xml"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.api_enable_users", "false"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.non_persistent_attrs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.non_persistent_attrs.0", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.non_persistent_attrs.1", "hair_color"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.should_trust_email_verified_connection", "always_set_emails_as_verified"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.sign_in_endpoint", "https://adfs.provider/wsfed"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionADFSConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.adfs", "name", fmt.Sprintf("Acceptance-Test-ADFS-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "strategy", "adfs"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.tenant_domain", "example.auth0.com"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.domain_aliases.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.domain_aliases.0", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.icon_url", "https://example.com/logo.svg"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.adfs_server", ""),
					resource.TestCheckResourceAttrSet("auth0_connection.adfs", "options.0.fed_metadata_xml"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.api_enable_users", "false"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.non_persistent_attrs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.non_persistent_attrs.0", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.non_persistent_attrs.1", "hair_color"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.should_trust_email_verified_connection", "never_set_emails_as_verified"),
					resource.TestCheckResourceAttr("auth0_connection.adfs", "options.0.sign_in_endpoint", "https://adfs.provider/wsfed"),
				),
			},
		},
	})
}

const testAccConnectionADFSConfig = `
resource "auth0_connection" "adfs" {
	name     = "Acceptance-Test-ADFS-{{.testName}}"
	strategy = "adfs"
	show_as_button = true

	options {
		tenant_domain = "example.auth0.com"
		domain_aliases = ["example.com"]
		icon_url = "https://example.com/logo.svg"
		adfs_server = "https://raw.githubusercontent.com/auth0/terraform-provider-auth0/b5ed4fc037bcf7be0a8953033a3c3ffa1be17083/test/data/federation_metadata.xml"
		sign_in_endpoint = "https://adfs.provider/wsfed"
		strategy_version = 2
		api_enable_users = false
		set_user_root_attributes = "on_each_login"
		non_persistent_attrs = ["gender","hair_color"]
		should_trust_email_verified_connection = "always_set_emails_as_verified"
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionADFSConfigUpdate = `
resource "auth0_connection" "adfs" {
	name     = "Acceptance-Test-ADFS-{{.testName}}"
	strategy = "adfs"
	show_as_button = true

	options {
		tenant_domain = "example.auth0.com"
		domain_aliases = ["example.com"]
		icon_url = "https://example.com/logo.svg"
		adfs_server = ""
		fed_metadata_xml = <<EOF
<?xml version="1.0" encoding="utf-8"?>
<EntityDescriptor entityID="https://example.com"
                  xmlns="urn:oasis:names:tc:SAML:2.0:metadata">
    <RoleDescriptor xsi:type="fed:ApplicationServiceType"
                    protocolSupportEnumeration="http://docs.oasis-open.org/wsfed/federation/200706"
                    xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
                    xmlns:fed="http://docs.oasis-open.org/wsfed/federation/200706">
        <fed:TargetScopes>
            <wsa:EndpointReference xmlns:wsa="http://www.w3.org/2005/08/addressing">
                <wsa:Address>https://adfs.provider/</wsa:Address>
            </wsa:EndpointReference>
        </fed:TargetScopes>
        <fed:ApplicationServiceEndpoint>
            <wsa:EndpointReference xmlns:wsa="http://www.w3.org/2005/08/addressing">
                <wsa:Address>https://adfs.provider/wsfed</wsa:Address>
            </wsa:EndpointReference>
        </fed:ApplicationServiceEndpoint>
        <fed:PassiveRequestorEndpoint>
            <wsa:EndpointReference xmlns:wsa="http://www.w3.org/2005/08/addressing">
                <wsa:Address>https://adfs.provider/wsfed</wsa:Address>
            </wsa:EndpointReference>
        </fed:PassiveRequestorEndpoint>
    </RoleDescriptor>
    <IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
        <SingleLogoutService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect"
                             Location="https://adfs.provider/sign_out"/>
        <SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect"
                             Location="https://adfs.provider/sign_in"/>
    </IDPSSODescriptor>
</EntityDescriptor>

EOF
		sign_in_endpoint = "https://adfs.provider/wsfed"
		api_enable_users = false
		should_trust_email_verified_connection = "never_set_emails_as_verified"
		set_user_root_attributes = "on_first_login"
		non_persistent_attrs = ["gender","hair_color"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionOIDC(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "name", fmt.Sprintf("Acceptance-Test-OIDC-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "strategy", "oidc"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.domain_aliases.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.type", "back_channel"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.send_back_channel_nonce", "true"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.issuer", "https://api.login.yahoo.com"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.jwks_uri", "https://api.login.yahoo.com/openid/v1/certs"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.discovery_url", "https://api.login.yahoo.com/.well-known/openid-configuration"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint", "https://api.login.yahoo.com/oauth2/get_token"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.userinfo_endpoint", "https://api.login.yahoo.com/openid/v1/userinfo"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.authorization_endpoint", "https://api.login.yahoo.com/oauth2/request_auth"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.non_persistent_attrs.*", "hair_color"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint_auth_signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint_jwtca_aud_format", "issuer"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.0", "RS256"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.1", "ES256"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.connection_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.connection_settings.0.pkce", "disabled"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.0.mapping_mode", "bind_all"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.dpop_signing_alg", "ES256"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_session_expiry_supported", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.client_id", "1234567"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.client_secret", "1234567"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.domain_aliases.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.type", "back_channel"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.issuer", "https://www.paypalobjects.com"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.jwks_uri", "https://api.paypal.com/v1/oauth2/certs"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.discovery_url", "https://www.paypalobjects.com/.well-known/openid-configuration"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint", "https://api.paypal.com/v1/oauth2/token"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.userinfo_endpoint", "https://api.paypal.com/v1/oauth2/token/userinfo"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.authorization_endpoint", "https://www.paypal.com/signin/authorize"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint_auth_signing_alg", "RS384"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.#", "3"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.0", "RS256"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.1", "RS384"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.2", "ES256"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint_jwtca_aud_format", "token_endpoint"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.connection_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.connection_settings.0.pkce", "auto"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.0.mapping_mode", "use_map"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.0.userinfo_scope", "openid email profile groups"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.0.attributes", "{\"email\":\"${context.tokenset.email}\",\"email_verified\":\"${context.tokenset.email_verified}\",\"family_name\":\"${context.tokenset.family_name}\",\"given_name\":\"${context.tokenset.given_name}\",\"name\":\"${context.tokenset.name}\",\"nickname\":\"${context.tokenset.nickname}\",\"picture\":\"${context.tokenset.picture}\"}"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.dpop_signing_alg", "Ed25519"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_session_expiry_supported", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCConfigUpdateES384, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.type", "back_channel"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.dpop_signing_alg", "ES384"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCConfigUpdateES512, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.type", "back_channel"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.dpop_signing_alg", "ES512"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCConfigUpdateAgain, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.client_id", "1234567"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.client_secret", "1234567"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.domain_aliases.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.type", "front_channel"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.issuer", "https://www.paypalobjects.com"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.jwks_uri", "https://api.paypal.com/v1/oauth2/certs"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.discovery_url", "https://www.paypalobjects.com/.well-known/openid-configuration"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.token_endpoint", "https://api.paypal.com/v1/oauth2/token"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.userinfo_endpoint", "https://api.paypal.com/v1/oauth2/token/userinfo"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.authorization_endpoint", "https://www.paypal.com/signin/authorize"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oidc", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.connection_settings.#", "1"), // Gets set to a default if not provided.
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.attribute_map.#", "1"),       // Gets set to a default if not provided.
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCConfigEmptyIDTokenAlgs, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "options.0.id_token_signed_response_algs.#", "0"),
				),
			},
		},
	})
}

const testAccConnectionOIDCConfig = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDC-{{.testName}}"
	display_name     = "Acceptance-Test-OIDC-{{.testName}}"
	strategy = "oidc"
	show_as_button = true
	options {
		client_id        = "123456"
		client_secret    = "123456"
		domain_aliases = [
			"example.com",
			"api.example.com"
		]
		type                     = "back_channel"
		send_back_channel_nonce  = true
		issuer                   = "https://api.login.yahoo.com"
		jwks_uri                 = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url            = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint           = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint        = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint   = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                   = [ "openid", "email", "profile" ]
		set_user_root_attributes = "on_each_login"
		non_persistent_attrs     = ["gender","hair_color"]
		token_endpoint_auth_signing_alg = "RS256"
		token_endpoint_jwtca_aud_format = "issuer"
		id_token_signed_response_algs = ["RS256", "ES256"]
		upstream_params          = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})

		connection_settings {
			pkce = "disabled"
		}

		attribute_map {
			mapping_mode = "bind_all"
		}
		dpop_signing_alg = "ES256"
		id_token_session_expiry_supported = true
	}
}
`

const testAccConnectionOIDCConfigUpdate = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDC-{{.testName}}"
	display_name     = "Acceptance-Test-OIDC-{{.testName}}"
	strategy = "oidc"
	show_as_button = false
	options {
		client_id     = "1234567"
		client_secret = "1234567"
		domain_aliases = [
			"example.com"
		]
		type                   = "back_channel"
		issuer                 = "https://www.paypalobjects.com"
		jwks_uri               = "https://api.paypal.com/v1/oauth2/certs"
		discovery_url          = "https://www.paypalobjects.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.paypal.com/v1/oauth2/token"
		userinfo_endpoint      = "https://api.paypal.com/v1/oauth2/token/userinfo"
		authorization_endpoint = "https://www.paypal.com/signin/authorize"
		scopes                 = [ "openid", "email" ]
		set_user_root_attributes = "on_first_login"
		token_endpoint_auth_signing_alg = "RS384"
		token_endpoint_jwtca_aud_format = "token_endpoint"
		id_token_signed_response_algs = ["RS256", "RS384", "ES256"]

		connection_settings {
			pkce = "auto"
		}

		attribute_map {
			mapping_mode   = "use_map"
			userinfo_scope = "openid email profile groups"
			attributes     = jsonencode({
				"name": "$${context.tokenset.name}",
				"email": "$${context.tokenset.email}",
				"email_verified": "$${context.tokenset.email_verified}",
				"nickname": "$${context.tokenset.nickname}",
				"picture": "$${context.tokenset.picture}",
				"given_name": "$${context.tokenset.given_name}",
				"family_name": "$${context.tokenset.family_name}"
		  	})
		}
		dpop_signing_alg = "Ed25519"
	}
}
`

const testAccConnectionOIDCConfigUpdateES384 = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDC-{{.testName}}"
	display_name     = "Acceptance-Test-OIDC-{{.testName}}"
	strategy = "oidc"
	show_as_button = false
	options {
		client_id     = "1234567"
		client_secret = "1234567"
		domain_aliases = [
			"example.com"
		]
		type                   = "back_channel"
		issuer                 = "https://www.paypalobjects.com"
		jwks_uri               = "https://api.paypal.com/v1/oauth2/certs"
		discovery_url          = "https://www.paypalobjects.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.paypal.com/v1/oauth2/token"
		userinfo_endpoint      = "https://api.paypal.com/v1/oauth2/token/userinfo"
		authorization_endpoint = "https://www.paypal.com/signin/authorize"
		scopes                 = [ "openid", "email" ]
		set_user_root_attributes = "on_first_login"

		connection_settings {
			pkce = "auto"
		}

		attribute_map {
			mapping_mode = "bind_all"
		}
		dpop_signing_alg = "ES384"
	}
}
`

const testAccConnectionOIDCConfigUpdateES512 = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDC-{{.testName}}"
	display_name     = "Acceptance-Test-OIDC-{{.testName}}"
	strategy = "oidc"
	show_as_button = false
	options {
		client_id     = "1234567"
		client_secret = "1234567"
		domain_aliases = [
			"example.com"
		]
		type                   = "back_channel"
		issuer                 = "https://www.paypalobjects.com"
		jwks_uri               = "https://api.paypal.com/v1/oauth2/certs"
		discovery_url          = "https://www.paypalobjects.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.paypal.com/v1/oauth2/token"
		userinfo_endpoint      = "https://api.paypal.com/v1/oauth2/token/userinfo"
		authorization_endpoint = "https://www.paypal.com/signin/authorize"
		scopes                 = [ "openid", "email" ]
		set_user_root_attributes = "on_first_login"

		connection_settings {
			pkce = "auto"
		}

		attribute_map {
			mapping_mode = "bind_all"
		}
		dpop_signing_alg = "ES512"
	}
}
`

const testAccConnectionOIDCConfigUpdateAgain = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDC-{{.testName}}"
	display_name     = "Acceptance-Test-OIDC-{{.testName}}"
	strategy = "oidc"
	show_as_button = false
	options {
		client_id     = "1234567"
		client_secret = "1234567"
		domain_aliases = [
			"example.com"
		]
		type                   = "front_channel"
		issuer                 = "https://www.paypalobjects.com"
		jwks_uri               = "https://api.paypal.com/v1/oauth2/certs"
		discovery_url          = "https://www.paypalobjects.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.paypal.com/v1/oauth2/token"
		userinfo_endpoint      = "https://api.paypal.com/v1/oauth2/token/userinfo"
		authorization_endpoint = "https://www.paypal.com/signin/authorize"
		scopes                 = [ "openid", "email" ]
		set_user_root_attributes = "on_first_login"
	}
}
`

const testAccConnectionOIDCConfigEmptyIDTokenAlgs = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDC-{{.testName}}"
	display_name     = "Acceptance-Test-OIDC-{{.testName}}"
	strategy = "oidc"
	show_as_button = false
	options {
		client_id     = "1234567"
		client_secret = "1234567"
		domain_aliases = [
			"example.com"
		]
		type                   = "front_channel"
		issuer                 = "https://www.paypalobjects.com"
		jwks_uri               = "https://api.paypal.com/v1/oauth2/certs"
		discovery_url          = "https://www.paypalobjects.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.paypal.com/v1/oauth2/token"
		userinfo_endpoint      = "https://api.paypal.com/v1/oauth2/token/userinfo"
		authorization_endpoint = "https://www.paypal.com/signin/authorize"
		scopes                 = [ "openid", "email" ]
		set_user_root_attributes = "on_first_login"
		id_token_signed_response_algs = []
	}
}
`

func TestAccConnectionCrossAppAccessRequestingApp(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// Create with cross_app_access_requesting_app active = true.
				Config: acctest.ParseTestName(testAccConnectionXAAConfigCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "strategy", "oidc"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.0.active", "true"),
				),
			},
			{
				// Update to active = false.
				Config: acctest.ParseTestName(testAccConnectionXAAConfigUpdateFalse, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.0.active", "false"),
				),
			},
			{
				// Unrelated update (display_name) preserves the sticky value.
				Config: acctest.ParseTestName(testAccConnectionXAAConfigUnrelatedUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "display_name", "XAA-Renamed"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.0.active", "false"),
				),
			},
			{
				// Removing the block is a no-op: the last-known value stays in state.
				Config: acctest.ParseTestName(testAccConnectionXAAConfigRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_requesting_app.0.active", "false"),
				),
			},
			{
				// Confirm the data source inherits the field from the resource schema.
				Config: acctest.ParseTestName(testAccConnectionXAAConfigDataSource, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.auth0_connection.oidc", "cross_app_access_requesting_app.#", "1"),
					resource.TestCheckResourceAttr("data.auth0_connection.oidc", "cross_app_access_requesting_app.0.active", "false"),
				),
			},
		},
	})
}

func TestAccConnectionCrossAppAccessRequestingAppNegative(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// Cross_app_access_requesting_app is only supported on oidc/okta strategies.
				// The API rejects other strategies (operation_not_supported); assert the error passes
				// through cleanly rather than being masked or pre-validated client-side.
				Config:      acctest.ParseTestName(testAccConnectionXAAConfigNonOIDC, t.Name()),
				ExpectError: regexp.MustCompile("Cross App Access Requesting App is not supported for this connection"),
			},
		},
	})
}

const testAccConnectionXAAConfigCreate = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-XAA-{{.testName}}"
	display_name   = "Acceptance-Test-XAA-{{.testName}}"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
	cross_app_access_requesting_app {
		active = true
	}
}
`

const testAccConnectionXAAConfigUpdateFalse = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-XAA-{{.testName}}"
	display_name   = "Acceptance-Test-XAA-{{.testName}}"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
	cross_app_access_requesting_app {
		active = false
	}
}
`

const testAccConnectionXAAConfigUnrelatedUpdate = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-XAA-{{.testName}}"
	display_name   = "XAA-Renamed"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
	cross_app_access_requesting_app {
		active = false
	}
}
`

const testAccConnectionXAAConfigRemoved = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-XAA-{{.testName}}"
	display_name   = "XAA-Renamed"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
}
`

const testAccConnectionXAAConfigDataSource = testAccConnectionXAAConfigRemoved + `
data "auth0_connection" "oidc" {
	connection_id = auth0_connection.oidc.id
}
`

const testAccConnectionXAAConfigNonOIDC = `
resource "auth0_connection" "auth0" {
	name     = "Acceptance-Test-XAA-Negative-{{.testName}}"
	strategy = "auth0"
	cross_app_access_requesting_app {
		active = true
	}
}
`

func TestAccConnectionSAMLCrossAppAccessRequestingApp(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// Create with the requesting app active.
				Config: acctest.ParseTestName(testAccConnectionSAMLXAAConfigCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "strategy", "samlp"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "cross_app_access_requesting_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "cross_app_access_requesting_app.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.client_id", "xaa-client-id"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.client_secret", "xaa-client-secret"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.token_endpoint_auth_method", "client_secret_post"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.token_endpoint_auth_signing_alg", "RS256"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.token_endpoint_jwtca_aud_format", "token_endpoint"),
					resource.TestCheckResourceAttrSet("auth0_connection.saml", "options.0.oidc_metadata"),
				),
			},
			{
				// Update the token endpoint options and deactivate the requesting app.
				Config: acctest.ParseTestName(testAccConnectionSAMLXAAConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "cross_app_access_requesting_app.0.active", "false"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.client_id", "xaa-client-id-updated"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.client_secret", "xaa-client-secret-updated"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.token_endpoint_auth_signing_alg", "ES256"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.token_endpoint_jwtca_aud_format", "issuer"),
				),
			},
		},
	})
}

const testAccConnectionSAMLXAAConfigCreate = `
resource "auth0_connection" "saml" {
	name         = "Acceptance-Test-SAML-XAA-{{.testName}}"
	display_name = "Acceptance-Test-SAML-XAA-{{.testName}}"
	strategy     = "samlp"
	options {
		sign_in_endpoint                = "https://idp.example.com/saml"
		signing_cert                    = "-----BEGIN CERTIFICATE-----\nMIIBiDCCAS+gAwIBAgIUHMzSMJdsccDo1jTxniPSsx6ZCW4wCgYIKoZIzj0EAwIw\nGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMB4XDTI2MTExODIwMjM1MFoXDTM2\nMTExNTIwMjM1MFowGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMFkwEwYHKoZI\nzj0CAQYIKoZIzj0DAQcDQgAETwFq4qSg0UFEsvI/k9IcGBtDkuw0JL8V7REmh9j2\nR6y1Yotr7vuIo893RC6G/hcL0dbQxB66wayM9G+bEQkJIKNTMFEwHQYDVR0OBBYE\nFAijYq3dBKd6W4URt51+dpsM23FsMB8GA1UdIwQYMBaAFAijYq3dBKd6W4URt51+\ndpsM23FsMA8GA1UdEwEB/wQFMAMBAf8wCgYIKoZIzj0EAwIDRwAwRAIgJKJBISwi\nZGqQjPduvmSFuHVKwnkRJfTJ71SqkK7O5CQCIFRpyK7aOd1IEZl/QbObLlqywYYe\n/9j5CWCCswU8Js9q\n-----END CERTIFICATE-----"
		client_id                       = "xaa-client-id"
		client_secret                   = "xaa-client-secret"
		token_endpoint_auth_method      = "client_secret_post"
		token_endpoint_auth_signing_alg = "RS256"
		token_endpoint_jwtca_aud_format = "token_endpoint"
		oidc_metadata = jsonencode({
			issuer                                = "https://idp.example.com"
			authorization_endpoint                = "https://idp.example.com/authorize"
			token_endpoint                        = "https://idp.example.com/token"
			jwks_uri                              = "https://idp.example.com/jwks"
			id_token_signing_alg_values_supported = ["RS256"]
		})
	}
	cross_app_access_requesting_app {
		active = true
	}
}
`

const testAccConnectionSAMLXAAConfigUpdate = `
resource "auth0_connection" "saml" {
	name         = "Acceptance-Test-SAML-XAA-{{.testName}}"
	display_name = "Acceptance-Test-SAML-XAA-{{.testName}}"
	strategy     = "samlp"
	options {
		sign_in_endpoint                = "https://idp.example.com/saml"
		signing_cert                    = "-----BEGIN CERTIFICATE-----\nMIIBiDCCAS+gAwIBAgIUHMzSMJdsccDo1jTxniPSsx6ZCW4wCgYIKoZIzj0EAwIw\nGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMB4XDTI2MTExODIwMjM1MFoXDTM2\nMTExNTIwMjM1MFowGjEYMBYGA1UEAwwPaWRwLmV4YW1wbGUuY29tMFkwEwYHKoZI\nzj0CAQYIKoZIzj0DAQcDQgAETwFq4qSg0UFEsvI/k9IcGBtDkuw0JL8V7REmh9j2\nR6y1Yotr7vuIo893RC6G/hcL0dbQxB66wayM9G+bEQkJIKNTMFEwHQYDVR0OBBYE\nFAijYq3dBKd6W4URt51+dpsM23FsMB8GA1UdIwQYMBaAFAijYq3dBKd6W4URt51+\ndpsM23FsMA8GA1UdEwEB/wQFMAMBAf8wCgYIKoZIzj0EAwIDRwAwRAIgJKJBISwi\nZGqQjPduvmSFuHVKwnkRJfTJ71SqkK7O5CQCIFRpyK7aOd1IEZl/QbObLlqywYYe\n/9j5CWCCswU8Js9q\n-----END CERTIFICATE-----"
		client_id                       = "xaa-client-id-updated"
		client_secret                   = "xaa-client-secret-updated"
		token_endpoint_auth_method      = "client_secret_post"
		token_endpoint_auth_signing_alg = "ES256"
		token_endpoint_jwtca_aud_format = "issuer"
		oidc_metadata = jsonencode({
			issuer                                = "https://idp.example.com"
			authorization_endpoint                = "https://idp.example.com/authorize"
			token_endpoint                        = "https://idp.example.com/token"
			jwks_uri                              = "https://idp.example.com/jwks"
			id_token_signing_alg_values_supported = ["RS256"]
		})
	}
	cross_app_access_requesting_app {
		active = false
	}
}
`

func TestAccConnectionConnectedAccounts(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// Create with connected_accounts active = true.
				Config: acctest.ParseTestName(testAccConnectionConnectedAccountsConfigCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "strategy", "oidc"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "connected_accounts.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "connected_accounts.0.active", "true"),
				),
			},
			{
				// Update to active = false.
				Config: acctest.ParseTestName(testAccConnectionConnectedAccountsConfigUpdateFalse, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "connected_accounts.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "connected_accounts.0.active", "false"),
				),
			},
			{
				// Removing the block is a no-op: the last-known value stays in state (proves the R9 guard).
				Config: acctest.ParseTestName(testAccConnectionConnectedAccountsConfigRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "connected_accounts.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "connected_accounts.0.active", "false"),
				),
			},
		},
	})
}

const testAccConnectionConnectedAccountsConfigCreate = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-CA-{{.testName}}"
	display_name   = "Acceptance-Test-CA-{{.testName}}"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
	connected_accounts {
		active = true
	}
}
`

const testAccConnectionConnectedAccountsConfigUpdateFalse = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-CA-{{.testName}}"
	display_name   = "Acceptance-Test-CA-{{.testName}}"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
	connected_accounts {
		active = false
	}
}
`

const testAccConnectionConnectedAccountsConfigRemoved = `
resource "auth0_connection" "oidc" {
	name           = "Acceptance-Test-CA-{{.testName}}"
	display_name   = "Acceptance-Test-CA-{{.testName}}"
	strategy       = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://api.login.yahoo.com"
		jwks_uri               = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url          = "https://api.login.yahoo.com/.well-known/openid-configuration"
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		userinfo_endpoint      = "https://api.login.yahoo.com/openid/v1/userinfo"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes                 = [ "openid", "email", "profile" ]
	}
}
`

func TestAccConnectionOkta(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionOktaConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.okta", "name", fmt.Sprintf("Acceptance-Test-Okta-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.okta", "strategy", "okta"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.domain_aliases.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.type", "back_channel"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.send_back_channel_nonce", "true"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.issuer", "https://domain.okta.com"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.jwks_uri", "https://domain.okta.com/oauth2/v1/keys"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint", "https://domain.okta.com/oauth2/v1/token"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.userinfo_endpoint", "https://domain.okta.com/oauth2/v1/userinfo"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.authorization_endpoint", "https://domain.okta.com/oauth2/v1/authorize"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.non_persistent_attrs.*", "hair_color"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.upstream_params", `{"screen_name":{"alias":"login_hint"}}`),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.icon_url", "https://example.com/logo.svg"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint_auth_signing_alg", "PS256"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint_jwtca_aud_format", "issuer"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.0", "RS256"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.1", "PS256"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.connection_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.connection_settings.0.pkce", "disabled"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.0.mapping_mode", "basic_profile"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_session_expiry_supported", "true"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOktaConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.okta", "name", fmt.Sprintf("Acceptance-Test-Okta-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.okta", "strategy", "okta"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.domain_aliases.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.type", "back_channel"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.send_back_channel_nonce", "true"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.issuer", "https://domain.okta.com"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.jwks_uri", "https://domain.okta.com/oauth2/v2/keys"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint", "https://domain.okta.com/oauth2/v2/token"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.userinfo_endpoint", "https://domain.okta.com/oauth2/v2/userinfo"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.authorization_endpoint", "https://domain.okta.com/oauth2/v2/authorize"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "profile"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.icon_url", "https://example.com/v2/logo.svg"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint_auth_signing_alg", "RS384"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint_jwtca_aud_format", "token_endpoint"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.connection_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.connection_settings.0.pkce", "auto"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.0", "PS384"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.1", "ES384"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.0.mapping_mode", "basic_profile"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.0.userinfo_scope", "openid email profile groups"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.0.attributes", "{\"email\":\"${context.tokenset.email}\",\"email_verified\":\"${context.tokenset.email_verified}\",\"family_name\":\"${context.tokenset.family_name}\",\"given_name\":\"${context.tokenset.given_name}\",\"name\":\"${context.tokenset.name}\",\"nickname\":\"${context.tokenset.nickname}\",\"picture\":\"${context.tokenset.picture}\"}"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_session_expiry_supported", "false"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOktaConfigUpdateAgain, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.okta", "name", fmt.Sprintf("Acceptance-Test-Okta-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.okta", "strategy", "okta"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.domain_aliases.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.issuer", "https://domain.okta.com"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.jwks_uri", "https://domain.okta.com/oauth2/v2/keys"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.token_endpoint", "https://domain.okta.com/oauth2/v2/token"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.userinfo_endpoint", "https://domain.okta.com/oauth2/v2/userinfo"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.authorization_endpoint", "https://domain.okta.com/oauth2/v2/authorize"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.scopes.*", "profile"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.okta", "options.0.non_persistent_attrs.*", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.icon_url", "https://example.com/v2/logo.svg"),
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.connection_settings.#", "1"), // Gets set to a default if not provided.
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.attribute_map.#", "1"),       // Gets set to a default if not provided.
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOktaConfigEmptyIDTokenAlgs, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.okta", "options.0.id_token_signed_response_algs.#", "0"),
				),
			},
		},
	})
}

const testAccConnectionOktaConfig = `
resource "auth0_connection" "okta" {
	name           = "Acceptance-Test-Okta-{{.testName}}"
	display_name   = "Acceptance-Test-Okta-{{.testName}}"
	strategy       = "okta"
	show_as_button = true
	options {
		client_id                = "123456"
		client_secret            = "123456"
		domain                   = "domain.okta.com"
		domain_aliases           = [ "example.com", "api.example.com" ]
		type                     = "back_channel"
		send_back_channel_nonce  = true
		issuer                   = "https://domain.okta.com"
		jwks_uri                 = "https://domain.okta.com/oauth2/v1/keys"
		token_endpoint           = "https://domain.okta.com/oauth2/v1/token"
		userinfo_endpoint        = "https://domain.okta.com/oauth2/v1/userinfo"
		authorization_endpoint   = "https://domain.okta.com/oauth2/v1/authorize"
		scopes                   = [ "openid", "profile", "email" ]
		non_persistent_attrs     = [ "gender", "hair_color" ]
		set_user_root_attributes = "on_each_login"
		icon_url                 = "https://example.com/logo.svg"
		token_endpoint_auth_signing_alg = "PS256"
		token_endpoint_jwtca_aud_format = "issuer"
		id_token_signed_response_algs = ["RS256", "PS256"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})

		connection_settings {
			pkce = "disabled"
		}

		attribute_map {
			mapping_mode = "basic_profile"
		}
		id_token_session_expiry_supported = true
	}
}
`

const testAccConnectionOktaConfigUpdate = `
resource "auth0_connection" "okta" {
	name           = "Acceptance-Test-Okta-{{.testName}}"
	display_name   = "Acceptance-Test-Okta-{{.testName}}"
	strategy       = "okta"
	show_as_button = false
	options {
		client_id                = "123456"
		client_secret            = "123456"
		domain                   = "domain.okta.com"
		domain_aliases           = [ "example.com" ]
		type                     = "back_channel"
		send_back_channel_nonce  = true
		issuer                   = "https://domain.okta.com"
		jwks_uri                 = "https://domain.okta.com/oauth2/v2/keys"
		token_endpoint           = "https://domain.okta.com/oauth2/v2/token"
		userinfo_endpoint        = "https://domain.okta.com/oauth2/v2/userinfo"
		authorization_endpoint   = "https://domain.okta.com/oauth2/v2/authorize"
		scopes                   = [ "openid", "profile"]
		non_persistent_attrs     = [ "gender" ]
		set_user_root_attributes = "on_first_login"
		icon_url                 = "https://example.com/v2/logo.svg"
		id_token_signed_response_algs = ["PS384", "ES384"]
		token_endpoint_auth_signing_alg = "RS384"
		token_endpoint_jwtca_aud_format = "token_endpoint"

		connection_settings {
			pkce = "auto"
		}

		attribute_map {
			mapping_mode   = "basic_profile"
			userinfo_scope = "openid email profile groups"
			attributes     = jsonencode({
				"name": "$${context.tokenset.name}",
				"email": "$${context.tokenset.email}",
				"email_verified": "$${context.tokenset.email_verified}",
				"nickname": "$${context.tokenset.nickname}",
				"picture": "$${context.tokenset.picture}",
				"given_name": "$${context.tokenset.given_name}",
				"family_name": "$${context.tokenset.family_name}"
		  	})
		}
	}
}
`

const testAccConnectionOktaConfigUpdateAgain = `
resource "auth0_connection" "okta" {
	name           = "Acceptance-Test-Okta-{{.testName}}"
	display_name   = "Acceptance-Test-Okta-{{.testName}}"
	strategy       = "okta"
	show_as_button = false
	options {
		client_id                = "123456"
		client_secret            = "123456"
		domain                   = "domain.okta.com"
		domain_aliases           = [ "example.com" ]
		type                     = "back_channel"
		send_back_channel_nonce  = true
		issuer                   = "https://domain.okta.com"
		jwks_uri                 = "https://domain.okta.com/oauth2/v2/keys"
		token_endpoint           = "https://domain.okta.com/oauth2/v2/token"
		userinfo_endpoint        = "https://domain.okta.com/oauth2/v2/userinfo"
		authorization_endpoint   = "https://domain.okta.com/oauth2/v2/authorize"
		scopes                   = [ "openid", "profile"]
		non_persistent_attrs     = [ "gender" ]
		set_user_root_attributes = "on_first_login"
		icon_url                 = "https://example.com/v2/logo.svg"
	}
}
`

const testAccConnectionOktaConfigEmptyIDTokenAlgs = `
resource "auth0_connection" "okta" {
	name           = "Acceptance-Test-Okta-{{.testName}}"
	display_name   = "Acceptance-Test-Okta-{{.testName}}"
	strategy       = "okta"
	show_as_button = false
	options {
		client_id                = "123456"
		client_secret            = "123456"
		domain                   = "domain.okta.com"
		domain_aliases           = [ "example.com" ]
		type                     = "back_channel"
		send_back_channel_nonce  = true
		issuer                   = "https://domain.okta.com"
		jwks_uri                 = "https://domain.okta.com/oauth2/v2/keys"
		token_endpoint           = "https://domain.okta.com/oauth2/v2/token"
		userinfo_endpoint        = "https://domain.okta.com/oauth2/v2/userinfo"
		authorization_endpoint   = "https://domain.okta.com/oauth2/v2/authorize"
		scopes                   = [ "openid", "profile"]
		non_persistent_attrs     = [ "gender" ]
		set_user_root_attributes = "on_first_login"
		icon_url                 = "https://example.com/v2/logo.svg"
		id_token_signed_response_algs = []
	}
}
`

func TestAccConnectionOAuth2(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionOAuth2Config, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "name", fmt.Sprintf("Acceptance-Test-OAuth2-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "strategy", "oauth2"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.client_id", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.client_secret", "123456"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.token_endpoint", "https://api.login.yahoo.com/oauth2/get_token"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.authorization_endpoint", "https://api.login.yahoo.com/oauth2/request_auth"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oauth2", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oauth2", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oauth2", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.scripts.fetchUserProfile", "function( { return callback(null) }"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.icon_url", ""),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.pkce_enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.custom_headers.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOAuth2ConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.client_id", "1234567"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.client_secret", "1234567"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.token_endpoint", "https://api.paypal.com/v1/oauth2/token"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.authorization_endpoint", "https://www.paypal.com/signin/authorize"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oauth2", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.oauth2", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.scripts.fetchUserProfile", "function( { return callback(null) }"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.icon_url", "https://cdn.paypal.com/assets/logo.png"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.pkce_enabled", "false"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.custom_headers.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.custom_headers.0.header", "bar"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.custom_headers.0.value", "foo"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.custom_headers.1.header", "foo"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.custom_headers.1.value", "bar"),
					resource.TestCheckResourceAttr("auth0_connection.oauth2", "options.0.use_oauth_spec_scope", "true"),
				),
			},
		},
	})
}

const testAccConnectionOAuth2Config = `
resource "auth0_connection" "oauth2" {
	name     = "Acceptance-Test-OAuth2-{{.testName}}"
	strategy = "oauth2"
	is_domain_connection = false
	options {
		client_id     = "123456"
		client_secret = "123456"
		strategy_version = 2
		token_endpoint         = "https://api.login.yahoo.com/oauth2/get_token"
		authorization_endpoint = "https://api.login.yahoo.com/oauth2/request_auth"
		scopes = [ "openid", "email", "profile" ]
		set_user_root_attributes = "on_each_login"
		scripts = {
			fetchUserProfile= "function( { return callback(null) }"
		}
		pkce_enabled = true
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionOAuth2ConfigUpdate = `
resource "auth0_connection" "oauth2" {
	name     = "Acceptance-Test-OAuth2-{{.testName}}"
	strategy = "oauth2"
	is_domain_connection = false
	options {
		client_id     = "1234567"
		client_secret = "1234567"
		token_endpoint         = "https://api.paypal.com/v1/oauth2/token"
		authorization_endpoint = "https://www.paypal.com/signin/authorize"
		scopes = [ "openid", "email" ]
		set_user_root_attributes = "on_first_login"
		icon_url = "https://cdn.paypal.com/assets/logo.png"
		scripts = {
			fetchUserProfile= "function( { return callback(null) }"
		}
		pkce_enabled = false
		custom_headers {
            header = "bar"
            value  = "foo"
        }
        custom_headers {
            header = "foo"
            value  = "bar"
        }
		use_oauth_spec_scope = true
	}
}
`

func TestAccConnectionSMS(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionSMSConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.sms", "name", fmt.Sprintf("Acceptance-Test-SMS-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.sms", "strategy", "sms"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.twilio_sid", "ABC123"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.twilio_token", "DEF456"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.totp.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.totp.0.time_step", "300"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.totp.0.length", "6"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
		},
	})
}

const testAccConnectionSMSConfig = `
resource "auth0_connection" "sms" {
	name = "Acceptance-Test-SMS-{{.testName}}"
	is_domain_connection = false
	strategy = "sms"
	options {
		disable_signup = false
		name = "SMS OTP"
		twilio_sid = "ABC123"
		twilio_token = "DEF456"
		from = "+12345678"
		syntax = "md_with_macros"
		template = "@@password@@"
		messaging_service_sid = "GHI789"
		brute_force_protection = true
		totp {
			time_step = 300
			length = 6
		}
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionCustomSMS(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionCustomSMSConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.sms", "name", fmt.Sprintf("Acceptance-Test-Custom-SMS-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.sms", "strategy", "sms"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.totp.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.totp.0.time_step", "300"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.totp.0.length", "6"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.gateway_url", "https://somewhere.com/sms-gateway"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.gateway_authentication.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.gateway_authentication.0.method", "bearer"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.gateway_authentication.0.subject", "test.us.auth0.com:sms"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.gateway_authentication.0.audience", "https://somewhere.com/sms-gateway"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.gateway_authentication.0.secret", "4e2680bb72ec2ae24836476dd37ed6c2"),
					resource.TestCheckResourceAttr("auth0_connection.sms", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
		},
	})
}

const testAccConnectionCustomSMSConfig = `
resource "auth0_connection" "sms" {
	name = "Acceptance-Test-Custom-SMS-{{.testName}}"
	is_domain_connection = false
	strategy = "sms"
	options {
		disable_signup = false
		name = "sms"
		from = "+12345678"
		syntax = "md_with_macros"
		template = "@@password@@"
		brute_force_protection = true
		totp {
			time_step = 300
			length = 6
		}
		provider = "sms_gateway"
		gateway_url = "https://somewhere.com/sms-gateway"
		gateway_authentication {
			method = "bearer"
			subject = "test.us.auth0.com:sms"
			audience = "https://somewhere.com/sms-gateway"
			secret = "4e2680bb72ec2ae24836476dd37ed6c2"
			secret_base64_encoded = false
		}
		forward_request_info = true
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionEmail(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionEmailConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.email", "name", fmt.Sprintf("Acceptance-Test-Email-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.email", "strategy", "email"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.from", "Magic Password <password@example.com>"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.subject", "Sign in!"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.totp.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.totp.0.time_step", "300"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.totp.0.length", "6"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.auth_params.%", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionEmailConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.totp.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.totp.0.time_step", "360"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.totp.0.length", "4"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.auth_params.%", "3"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.auth_params.scope", "openid email profile offline_access"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.auth_params.response_type", "code"),
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.auth_params.some_arbitrary_query_param", "some string"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionEmailConfigClearAuthParams, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.email", "options.0.auth_params.%", "0"),
				),
			},
		},
	})
}

const testAccConnectionEmailConfig = `
resource "auth0_connection" "email" {
	name = "Acceptance-Test-Email-{{.testName}}"
	is_domain_connection = false
	strategy = "email"
	options {
		disable_signup = false
		name = "Email OTP"
		from = "Magic Password <password@example.com>"
		subject = "Sign in!"
		syntax = "liquid"
		template = "<html><body><h1>Here's your password!</h1></body></html>"
		brute_force_protection = true
		totp {
			time_step = 300
			length = 6
		}
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}

`

const testAccConnectionEmailConfigUpdate = `
resource "auth0_connection" "email" {
	name = "Acceptance-Test-Email-{{.testName}}"
	is_domain_connection = false
	strategy = "email"
	options {
		disable_signup = false
		name = "Email OTP"
		from = "Magic Password <password@example.com>"
		subject = "Sign in!"
		syntax = "liquid"
		template = "<html><body><h1>Here's your password!</h1></body></html>"
		brute_force_protection = true
		totp {
			time_step = 360
			length = 4
		}
		auth_params = {
			scope = "openid email profile offline_access"
        	response_type = "code"
			some_arbitrary_query_param = "some string"
		}
	}
}
`

const testAccConnectionEmailConfigClearAuthParams = `
resource "auth0_connection" "email" {
	name = "Acceptance-Test-Email-{{.testName}}"
	is_domain_connection = false
	strategy = "email"
	options {
		disable_signup = false
		name = "Email OTP"
		from = "Magic Password <password@example.com>"
		subject = "Sign in!"
		syntax = "liquid"
		template = "<html><body><h1>Here's your password!</h1></body></html>"
		brute_force_protection = true
		totp {
			time_step = 360
			length = 4
		}
		auth_params = {}
	}
}
`

func TestAccConnectionSalesforce(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionSalesforceConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.salesforce_community", "name", fmt.Sprintf("Acceptance-Test-Salesforce-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.salesforce_community", "strategy", "salesforce-community"),
					resource.TestCheckResourceAttr("auth0_connection.salesforce_community", "options.0.community_base_url", "https://salesforce.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.salesforce_community", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
		},
	})
}

const testAccConnectionSalesforceConfig = `
resource "auth0_connection" "salesforce_community" {
	name = "Acceptance-Test-Salesforce-Connection-{{.testName}}"
	is_domain_connection = false
	strategy = "salesforce-community"
	options {
		client_id = "client-id"
		client_secret = "client-secret"
		community_base_url = "https://salesforce.example.com"
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionGoogleOAuth2(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionGoogleOAuth2Config, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "name", fmt.Sprintf("Acceptance-Test-Google-OAuth2-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "strategy", "google-oauth2"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.client_id", ""),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.client_secret", ""),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.allowed_audiences.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.allowed_audiences.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.allowed_audiences.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.scopes.#", "4"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.scopes.*", "email"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.scopes.*", "profile"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionGoogleOAuth2ConfigFreeformScopes, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.scopes.*", "drive"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.*", "https://www.googleapis.com/auth/business.manage"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionGoogleOAuth2ConfigFreeformScopesUpdated, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.*", "https://www.googleapis.com/auth/business.manage"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.*", "https://www.googleapis.com/auth/cloud-platform.read-only"),
				),
			},
			{
				// Omitting freeform_scopes while another option changes must keep the stored
				// scopes, because the update replaces options as a whole.
				Config: acctest.ParseTestName(testAccConnectionGoogleOAuth2ConfigFreeformScopesOmitted, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.allowed_audiences.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.#", "2"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionGoogleOAuth2ConfigFreeformScopesCleared, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_oauth2", "options.0.freeform_scopes.#", "0"),
				),
			},
		},
	})
}

const testAccConnectionGoogleOAuth2ConfigFreeformScopes = `
resource "auth0_connection" "google_oauth2" {
	name = "Acceptance-Test-Google-OAuth2-{{.testName}}"
	is_domain_connection = false
	strategy = "google-oauth2"
	options {
		client_id = ""
		client_secret = ""
		allowed_audiences = [ "example.com", "api.example.com" ]
		scopes = [ "email", "profile", "drive" ]
		freeform_scopes = [ "https://www.googleapis.com/auth/business.manage" ]
		set_user_root_attributes = "on_each_login"
	}
}
`

const testAccConnectionGoogleOAuth2ConfigFreeformScopesUpdated = `
resource "auth0_connection" "google_oauth2" {
	name = "Acceptance-Test-Google-OAuth2-{{.testName}}"
	is_domain_connection = false
	strategy = "google-oauth2"
	options {
		client_id = ""
		client_secret = ""
		allowed_audiences = [ "example.com", "api.example.com" ]
		scopes = [ "email", "profile", "drive" ]
		freeform_scopes = [
			"https://www.googleapis.com/auth/business.manage",
			"https://www.googleapis.com/auth/cloud-platform.read-only"
		]
		set_user_root_attributes = "on_each_login"
	}
}
`

const testAccConnectionGoogleOAuth2ConfigFreeformScopesOmitted = `
resource "auth0_connection" "google_oauth2" {
	name = "Acceptance-Test-Google-OAuth2-{{.testName}}"
	is_domain_connection = false
	strategy = "google-oauth2"
	options {
		client_id = ""
		client_secret = ""
		allowed_audiences = [ "example.com" ]
		scopes = [ "email", "profile", "drive" ]
		set_user_root_attributes = "on_each_login"
	}
}
`

const testAccConnectionGoogleOAuth2ConfigFreeformScopesCleared = `
resource "auth0_connection" "google_oauth2" {
	name = "Acceptance-Test-Google-OAuth2-{{.testName}}"
	is_domain_connection = false
	strategy = "google-oauth2"
	options {
		client_id = ""
		client_secret = ""
		allowed_audiences = [ "example.com" ]
		scopes = [ "email", "profile", "drive" ]
		freeform_scopes = []
		set_user_root_attributes = "on_each_login"
	}
}
`

const testAccConnectionGoogleOAuth2Config = `
resource "auth0_connection" "google_oauth2" {
	name = "Acceptance-Test-Google-OAuth2-{{.testName}}"
	is_domain_connection = false
	strategy = "google-oauth2"
	options {
		client_id = ""
		client_secret = ""
		allowed_audiences = [ "example.com", "api.example.com" ]
		scopes = [ "email", "profile", "gmail", "youtube" ]
		set_user_root_attributes = "on_each_login"
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionGoogleApps(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionGoogleApps, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "name", fmt.Sprintf("Acceptance-Test-Google-Apps-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "strategy", "google-apps"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.client_id", ""),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.client_secret", ""),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.tenant_domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.domain_aliases.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.api_enable_users", "true"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.map_user_id_to_id", "true"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.scopes.*", "ext_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.scopes.*", "ext_groups"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionGoogleAppsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "name", fmt.Sprintf("Acceptance-Test-Google-Apps-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "strategy", "google-apps"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.client_id", ""),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.client_secret", ""),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.tenant_domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.domain_aliases.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.domain_aliases.*", "example.com"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.domain_aliases.*", "api.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.api_enable_users", "true"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.map_user_id_to_id", "true"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.scopes.*", "ext_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.google_apps", "options.0.scopes.*", "ext_groups"),
					resource.TestCheckResourceAttr("auth0_connection.google_apps", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
		},
	})
}

const testAccConnectionGoogleApps = `
resource "auth0_connection" "google_apps" {
	name = "Acceptance-Test-Google-Apps-{{.testName}}"
	is_domain_connection = false
	strategy = "google-apps"
	show_as_button = false
	options {
		client_id = ""
		client_secret = ""
		domain = "example.com"
		tenant_domain = "example.com"
		domain_aliases = [ "example.com", "api.example.com" ]
		api_enable_users = true
		set_user_root_attributes = "on_each_login"
		map_user_id_to_id = true
		scopes = [ "ext_profile", "ext_groups" ]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionGoogleAppsUpdate = `
resource "auth0_connection" "google_apps" {
	name = "Acceptance-Test-Google-Apps-{{.testName}}"
	is_domain_connection = false
	strategy = "google-apps"
	show_as_button = false
	options {
		client_id = ""
		client_secret = ""
		domain = "example.com"
		tenant_domain = "example.com"
		domain_aliases = [ "example.com", "api.example.com" ]
		api_enable_users = true
		set_user_root_attributes = "on_first_login"
		map_user_id_to_id = true
		scopes = [ "ext_profile", "ext_groups" ]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionFacebook(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionFacebookConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.facebook", "name", fmt.Sprintf("Acceptance-Test-Facebook-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "strategy", "facebook"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.client_id", "client_id"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.client_secret", "client_secret"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.scopes.#", "4"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.facebook", "options.0.scopes.*", "public_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.facebook", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionFacebookConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.facebook", "name", fmt.Sprintf("Acceptance-Test-Facebook-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "strategy", "facebook"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.client_id", "client_id_update"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.client_secret", "client_secret_update"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.facebook", "options.0.scopes.*", "public_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.facebook", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.facebook", "options.0.upstream_params", ""),
				),
			},
		},
	})
}

const testAccConnectionFacebookConfig = `
resource "auth0_connection" "facebook" {
	name = "Acceptance-Test-Facebook-{{.testName}}"
	is_domain_connection = false
	strategy = "facebook"
	options {
		client_id = "client_id"
		client_secret = "client_secret"
		scopes = [ "public_profile", "email", "groups_access_member_info", "user_birthday" ]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionFacebookConfigUpdate = `
resource "auth0_connection" "facebook" {
	name = "Acceptance-Test-Facebook-{{.testName}}"
	is_domain_connection = false
	strategy = "facebook"
	options {
		client_id = "client_id_update"
		client_secret = "client_secret_update"
		scopes = [ "public_profile", "email" ]
	}
}
`

func TestAccConnectionApple(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionAppleConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.apple", "name", fmt.Sprintf("Acceptance-Test-Apple-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.apple", "strategy", "apple"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.client_id", "client_id"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.client_secret", "-----BEGIN PRIVATE KEY-----\nMIHBAgEAMA0GCSqGSIb3DQEBAQUABIGsMIGpAgEAAiEA3+luhVHxSJ8cv3VNzQDP\nEL6BPs7FjBq4oro0MWM+QJMCAwEAAQIgWbq6/pRK4/ZXV+ZTSj7zuxsWZuK5i3ET\nfR2TCEkZR3kCEQD2ElqDr/pY5aHA++9HioY9AhEA6PIxC1c/K3gJqu+K+EsfDwIQ\nG5MS8Y7Wzv9skOOqfKnZQQIQdG24vaZZ2GwiyOD5YKiLWQIQYNtrb3j0BWsT4LI+\nN9+l1g==\n-----END PRIVATE KEY-----"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.team_id", "team_id"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.key_id", "key_id"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.apple", "options.0.scopes.*", "name"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.apple", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionAppleConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.team_id", "team_id_update"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.key_id", "key_id_update"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.apple", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.apple", "options.0.upstream_params", ""),
				),
			},
		},
	})
}

const testAccConnectionAppleConfig = `
resource "auth0_connection" "apple" {
	name = "Acceptance-Test-Apple-{{.testName}}"
	is_domain_connection = false
	strategy = "apple"
	options {
		client_id = "client_id"
		client_secret = "-----BEGIN PRIVATE KEY-----\nMIHBAgEAMA0GCSqGSIb3DQEBAQUABIGsMIGpAgEAAiEA3+luhVHxSJ8cv3VNzQDP\nEL6BPs7FjBq4oro0MWM+QJMCAwEAAQIgWbq6/pRK4/ZXV+ZTSj7zuxsWZuK5i3ET\nfR2TCEkZR3kCEQD2ElqDr/pY5aHA++9HioY9AhEA6PIxC1c/K3gJqu+K+EsfDwIQ\nG5MS8Y7Wzv9skOOqfKnZQQIQdG24vaZZ2GwiyOD5YKiLWQIQYNtrb3j0BWsT4LI+\nN9+l1g==\n-----END PRIVATE KEY-----"
		team_id = "team_id"
		key_id = "key_id"
		scopes = ["email", "name"]
		set_user_root_attributes = "on_each_login"
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionAppleConfigUpdate = `
resource "auth0_connection" "apple" {
	name = "Acceptance-Test-Apple-{{.testName}}"
	is_domain_connection = false
	strategy = "apple"
	options {
		client_id = "client_id"
		client_secret = "-----BEGIN PRIVATE KEY-----\nMIHBAgEAMA0GCSqGSIb3DQEBAQUABIGsMIGpAgEAAiEA3+luhVHxSJ8cv3VNzQDP\nEL6BPs7FjBq4oro0MWM+QJMCAwEAAQIgWbq6/pRK4/ZXV+ZTSj7zuxsWZuK5i3ET\nfR2TCEkZR3kCEQD2ElqDr/pY5aHA++9HioY9AhEA6PIxC1c/K3gJqu+K+EsfDwIQ\nG5MS8Y7Wzv9skOOqfKnZQQIQdG24vaZZ2GwiyOD5YKiLWQIQYNtrb3j0BWsT4LI+\nN9+l1g==\n-----END PRIVATE KEY-----"
		team_id = "team_id_update"
		key_id = "key_id_update"
		scopes = ["email"]
		set_user_root_attributes = "on_first_login"
	}
}
`

func TestAccConnectionLinkedin(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionLinkedinConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "name", fmt.Sprintf("Acceptance-Test-Linkedin-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "strategy", "linkedin"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.client_id", "client_id"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.client_secret", "client_secret"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.linkedin", "options.0.scopes.*", "basic_profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.linkedin", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionLinkedinConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.client_id", "client_id_update"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.client_secret", "client_secret_update"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.linkedin", "options.0.scopes.*", "basic_profile"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.scopes.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.linkedin", "options.0.upstream_params", ""),
				),
			},
		},
	})
}

const testAccConnectionLinkedinConfig = `
resource "auth0_connection" "linkedin" {
	name = "Acceptance-Test-Linkedin-{{.testName}}"
	is_domain_connection = false
	strategy = "linkedin"
	options {
		client_id = "client_id"
		client_secret = "client_secret"
		strategy_version = 2
		scopes = [ "basic_profile", "profile", "email" ]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionLinkedinConfigUpdate = `
resource "auth0_connection" "linkedin" {
	name = "Acceptance-Test-Linkedin-{{.testName}}"
	is_domain_connection = false
	strategy = "linkedin"
	options {
		client_id = "client_id_update"
		client_secret = "client_secret_update"
		strategy_version = 2
		scopes = [ "basic_profile", "profile" ]
	}
}
`

func TestAccConnectionLine(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionLineConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.line", "name", "line"),
					resource.TestCheckResourceAttr("auth0_connection.line", "strategy", "line"),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.client_id", ""),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.client_secret", ""),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.scopes.#", "3"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.line", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.line", "options.0.scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.line", "options.0.scopes.*", "email"),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.email", "true"),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.set_user_root_attributes", "on_each_login"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionLineConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.client_id", ""),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.client_secret", ""),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.line", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.line", "options.0.scopes.*", "openid"),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.email", "false"),
					resource.TestCheckResourceAttr("auth0_connection.line", "options.0.set_user_root_attributes", "on_first_login"),
				),
			},
		},
	})
}

const testAccConnectionLineConfig = `
resource "auth0_connection" "line" {
	name = "line"
	is_domain_connection = false
	strategy = "line"
	options {
		client_id = ""
		client_secret = ""
		scopes = ["profile", "openid", "email"]
		email = true
		set_user_root_attributes = "on_each_login"
	}
}
`

const testAccConnectionLineConfigUpdate = `
resource "auth0_connection" "line" {
	name = "line"
	is_domain_connection = false
	strategy = "line"
	options {
		client_id = ""
		client_secret = ""
		scopes = ["profile", "openid"]
		email = false
		set_user_root_attributes = "on_first_login"
	}
}
`

func TestAccConnectionGitHub(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionGitHubConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.github", "name", fmt.Sprintf("Acceptance-Test-GitHub-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.github", "strategy", "github"),
					resource.TestCheckResourceAttr("auth0_connection.github", "options.0.client_id", "client-id"),
					resource.TestCheckResourceAttr("auth0_connection.github", "options.0.client_secret", "client-secret"),
					resource.TestCheckResourceAttr("auth0_connection.github", "options.0.scopes.#", "20"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "email"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "follow"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_repo_hook"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "admin_public_key"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "write_public_key"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "write_repo_hook"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "write_org"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_user"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "admin_repo_hook"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "admin_org"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "repo"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "repo_status"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_org"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "gist"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "repo_deployment"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "public_repo"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "notifications"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "delete_repo"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_public_key"),
					resource.TestCheckResourceAttr("auth0_connection.github", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionGitHubConfigRemoveScopes, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.github", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "email"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "profile"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionGitHubConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.github", "options.0.scopes.#", "20"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "email"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "profile"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "follow"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_repo_hook"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "admin_public_key"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "write_public_key"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "write_repo_hook"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "write_org"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_user"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "admin_repo_hook"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "admin_org"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "repo"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "repo_status"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_org"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "gist"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "repo_deployment"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "public_repo"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "notifications"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "delete_repo"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.github", "options.0.scopes.*", "read_public_key"),
				),
			},
		},
	})
}

const testAccConnectionGitHubConfig = `
resource "auth0_connection" "github" {
	name = "Acceptance-Test-GitHub-{{.testName}}"
	strategy = "github"
	options {
		client_id = "client-id"
		client_secret = "client-secret"
		scopes = [ "email", "profile", "read_user", "follow", "public_repo", "repo", "repo_deployment", "repo_status",
				   "delete_repo", "notifications", "gist", "read_repo_hook", "write_repo_hook", "admin_repo_hook",
				   "read_org", "admin_org", "read_public_key", "write_public_key", "admin_public_key", "write_org"
		]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionGitHubConfigRemoveScopes = `
resource "auth0_connection" "github" {
	name = "Acceptance-Test-GitHub-{{.testName}}"
	strategy = "github"
	options {
		client_id = "client-id"
		client_secret = "client-secret"
		scopes = [ "email", "profile"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

func TestAccConnectionWindowslive(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionWindowsliveConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "name", fmt.Sprintf("Acceptance-Test-Windowslive-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "strategy", "windowslive"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.client_id", "client_id"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.client_secret", "client_secret"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.windowslive", "options.0.scopes.*", "signin"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.windowslive", "options.0.scopes.*", "graph_user"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionWindowsliveConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "name", fmt.Sprintf("Acceptance-Test-Windowslive-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "strategy", "windowslive"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.client_id", "client_id_update"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.client_secret", "client_secret_update"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.windowslive", "options.0.scopes.*", "signin"),
					resource.TestCheckResourceAttr("auth0_connection.windowslive", "options.0.upstream_params", ""),
				),
			},
		},
	})
}

const testAccConnectionWindowsliveConfig = `
resource "auth0_connection" "windowslive" {
	name = "Acceptance-Test-Windowslive-{{.testName}}"
	is_domain_connection = false
	strategy = "windowslive"
	options {
		client_id = "client_id"
		client_secret = "client_secret"
		strategy_version = 2
		scopes = ["signin", "graph_user"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
	}
}
`

const testAccConnectionWindowsliveConfigUpdate = `
resource "auth0_connection" "windowslive" {
	name = "Acceptance-Test-Windowslive-{{.testName}}"
	is_domain_connection = false
	strategy = "windowslive"
	options {
		client_id = "client_id_update"
		client_secret = "client_secret_update"
		strategy_version = 2
		scopes = ["signin"]
	}
}
`

func TestAccConnectionConfiguration(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionConfigurationCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.%", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.foo", "xxx"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.bar", "zzz"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionConfigurationUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.%", "3"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.foo", "xxx"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.bar", "yyy"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.configuration.baz", "zzz"),
				),
			},
		},
	})
}

func TestAccConnectionConfigurationFailsToUpdateWhenEncounteringUnmanagedSecrets(t *testing.T) {
	if os.Getenv("AUTH0_DOMAIN") != acctest.RecordingsDomain {
		// Only run with recorded HTTP requests because it is required to import an
		// already existing database connection with configuration secrets that
		// is created outside the scope of terraform.
		t.Skip()
	}

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: `
resource "auth0_connection" "my_connection" {
	name = "Unmanaged-Secrets"
	strategy = "auth0"
}`,
				ResourceName:       "auth0_connection.my_connection",
				ImportState:        true,
				ImportStateId:      "con_8yq21qxhWtFQi0aM",
				ImportStatePersist: true,
			},
			{
				Config: `
resource "auth0_connection" "my_connection" {
	name = "Unmanaged-Secrets"
	strategy = "auth0"
	options {
		configuration = {
			foo = "xxx"
		}
	}
}`,
				ExpectError: regexp.MustCompile("Detected a configuration secret not managed through terraform"),
			},
		},
	})
}

const testAccConnectionConfigurationCreate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	is_domain_connection = true
	strategy = "auth0"
	options {
		brute_force_protection = true
		configuration = {
			foo = "xxx"
			bar = "zzz"
		}
	}
}
`

const testAccConnectionConfigurationUpdate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-Connection-{{.testName}}"
	is_domain_connection = true
	strategy = "auth0"
	options {
		brute_force_protection = true
		configuration = {
			foo = "xxx"
			bar = "yyy"
			baz = "zzz"
		}
	}
}
`

func TestAccConnectionSAML(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testConnectionSAMLConfigCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-SAML-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "display_name", fmt.Sprintf("Acceptance-Test-SAML-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "samlp"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.global_token_revocation_jwt_iss", "issuer.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.global_token_revocation_jwt_sub", "user123"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_out_endpoint", "https://saml-from-metadata-xml.provider/sign_out"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_in_endpoint", "https://saml-from-metadata-xml.provider/sign_in"),
					resource.TestCheckResourceAttrSet("auth0_connection.my_connection", "options.0.signing_cert"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.disable_sign_out", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.strategy_version", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.entity_id", ""),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_authorize_query", "type=code&timeout=30"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.fields_map", "{\"email\":[\"emailaddress\",\"nameidentifier\"],\"family_name\":\"surname\",\"name\":[\"name\",\"nameidentifier\"]}"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.metadata_url", ""),
					resource.TestCheckResourceAttrSet("auth0_connection.my_connection", "options.0.metadata_xml"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.signing_key.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.signing_key.0.cert", "-----BEGIN PUBLIC KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.signing_key.0.key", "-----BEGIN PRIVATE KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.decryption_key.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.decryption_key.0.key", "-----BEGIN PRIVATE KEY-----\n...{your private key here}...\n-----END PRIVATE KEY-----"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.decryption_key.0.cert", "-----BEGIN CERTIFICATE-----\n...{your public key cert here}...\n-----END CERTIFICATE-----"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.destination_url", "https://example.com/saml/destination"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.recipient_url", "https://example.com/saml/recipient"),
				),
			},
			{
				Config: acctest.ParseTestName(testConnectionSAMLConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_authorize_query", "type=code&timeout=60"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_in_endpoint", "https://saml-from-metadata-xml.provider/sign_in"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_out_endpoint", "https://saml-from-metadata-xml.provider/sign_out"),
					resource.TestCheckResourceAttrSet("auth0_connection.my_connection", "options.0.signing_cert"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.disable_sign_out", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.entity_id", "example"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.fields_map", "{\"email\":[\"emailaddress\",\"nameidentifier\"],\"family_name\":\"appelido\",\"name\":[\"name\"]}"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.metadata_url", "https://raw.githubusercontent.com/auth0/terraform-provider-auth0/132b28c30dfafbe018db0efe3ce2c98c452d4f9c/test/data/saml_metadata.xml"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.metadata_xml", ""),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.signing_key.#", "0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.upstream_params", ""),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.decryption_key.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.decryption_key.0.key", "-----BEGIN PRIVATE KEY-----\n...{your updated private key here}...\n-----END PRIVATE KEY-----"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.decryption_key.0.cert", "-----BEGIN CERTIFICATE-----\n...{your updated public key cert here}...\n-----END CERTIFICATE-----"),
				),
			},
		},
	})
}

const testConnectionSAMLConfigCreate = `
resource "auth0_connection" "my_connection" {
	name           = "Acceptance-Test-SAML-{{.testName}}"
	display_name   = "Acceptance-Test-SAML-{{.testName}}"
	strategy       = "samlp"
	show_as_button = false
	options {
		global_token_revocation_jwt_iss = "issuer.example.com"
		global_token_revocation_jwt_sub = "user123"
		signing_key {
			key = "-----BEGIN PRIVATE KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"
       		cert = "-----BEGIN PUBLIC KEY-----\nMIGf...bpP/t3\n+JGNGIRMj1hF1rnb6QIDAQAB\n-----END PUBLIC KEY-----\n"
		}

		decryption_key {
			key  = "-----BEGIN PRIVATE KEY-----\n...{your private key here}...\n-----END PRIVATE KEY-----"
			cert = "-----BEGIN CERTIFICATE-----\n...{your public key cert here}...\n-----END CERTIFICATE-----"
		}

		disable_sign_out         = false
		user_id_attribute        = "https://saml.provider/imi/ns/identity-200810"
		strategy_version         = 2
		tenant_domain            = "example.com"
		domain_aliases           = ["example.com", "example.coz"]
		protocol_binding         = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
		request_template         = "<samlp:AuthnRequest xmlns:samlp=\"urn:oasis:names:tc:SAML:2.0:protocol\"\n@@AssertServiceURLAndDestination@@\n    ID=\"@@ID@@\"\n    IssueInstant=\"@@IssueInstant@@\"\n    ProtocolBinding=\"@@ProtocolBinding@@\" Version=\"2.0\">\n    <saml:Issuer xmlns:saml=\"urn:oasis:names:tc:SAML:2.0:assertion\">@@Issuer@@</saml:Issuer>\n</samlp:AuthnRequest>"
		signature_algorithm      = "rsa-sha256"
		digest_algorithm         = "sha256"
		icon_url                 = "https://example.com/logo.svg"
		set_user_root_attributes = "on_each_login"
		destination_url          = "https://example.com/saml/destination"
		recipient_url            = "https://example.com/saml/recipient"

		fields_map = jsonencode({
			"name": ["name", "nameidentifier"]
			"email": ["emailaddress", "nameidentifier"]
			"family_name": "surname"
		})

		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})

		idp_initiated {
			enabled = true
			client_id              = "client_id"
			client_protocol        = "samlp"
			client_authorize_query = "type=code&timeout=30"
		}

		metadata_xml = <<EOF
		<?xml version="1.0"?>
<md:EntityDescriptor xmlns:md="urn:oasis:names:tc:SAML:2.0:metadata" entityID="https://example.com">
    <md:IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
        <md:SingleLogoutService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="https://saml-from-metadata-xml.provider/sign_out"/>
        <md:SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="https://saml-from-metadata-xml.provider/sign_in"/>
        <md:KeyDescriptor use="signing">
            <ds:KeyInfo xmlns:ds="http://www.w3.org/2000/09/xmldsig#">
                <ds:X509Data>
                    <ds:X509Certificate>
                        MIIDtTCCAp2gAwIBAgIJAMKR/NsyfcazMA0GCSqGSIb3DQEBBQUAMEUxCzAJBgNV
                        BAYTAkFVMRMwEQYDVQQIEwpTb21lLVN0YXRlMSEwHwYDVQQKExhJbnRlcm5ldCBX
                        aWRnaXRzIFB0eSBMdGQwHhcNMTIxMTEyMjM0MzQxWhcNMTYxMjIxMjM0MzQxWjBF
                        MQswCQYDVQQGEwJBVTETMBEGA1UECBMKU29tZS1TdGF0ZTEhMB8GA1UEChMYSW50
                        ZXJuZXQgV2lkZ2l0cyBQdHkgTHRkMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIB
                        CgKCAQEAvtH4wKLYlIXZlfYQFJtXZVC3fD8XMarzwvb/fHUyJ6NvNStN+H7GHp3/
                        QhZbSaRyqK5hu5xXtFLgnI0QG8oE1NlXbczjH45LeHWhPIdc2uHSpzXic78kOugM
                        Y1vng4J10PF6+T2FNaiv0iXeIQq9xbwwPYpflViQyJnzGCIZ7VGan6GbRKzyTKcB
                        58yx24pJq+CviLXEY52TIW1l5imcjGvLtlCp1za9qBZa4XGoVqHi1kRXkdDSHty6
                        lZWj3KxoRvTbiaBCH+75U7rifS6fR9lqjWE57bCGoz7+BBu9YmPKtI1KkyHFqWpx
                        aJc/AKf9xgg+UumeqVcirUmAsHJrMwIDAQABo4GnMIGkMB0GA1UdDgQWBBTs83nk
                        LtoXFlmBUts3EIxcVvkvcjB1BgNVHSMEbjBsgBTs83nkLtoXFlmBUts3EIxcVvkv
                        cqFJpEcwRTELMAkGA1UEBhMCQVUxEzARBgNVBAgTClNvbWUtU3RhdGUxITAfBgNV
                        BAoTGEludGVybmV0IFdpZGdpdHMgUHR5IEx0ZIIJAMKR/NsyfcazMAwGA1UdEwQF
                        MAMBAf8wDQYJKoZIhvcNAQEFBQADggEBABw7w/5k4d5dVDgd/OOOmXdaaCIKvt7d
                        3ntlv1SSvAoKT8d8lt97Dm5RrmefBI13I2yivZg5bfTge4+vAV6VdLFdWeFp1b/F
                        OZkYUv6A8o5HW0OWQYVX26zIqBcG2Qrm3reiSl5BLvpj1WSpCsYvs5kaO4vFpMak
                        /ICgdZD+rxwxf8Vb/6fntKywWSLgwKH3mJ+Z0kRlpq1g1oieiOm1/gpZ35s0Yuor
                        XZba9ptfLCYSggg/qc3d3d0tbHplKYkwFm7f5ORGHDSD5SJm+gI7RPE+4bO8q79R
                        PAfbG1UGuJ0b/oigagciHhJp851SQRYf3JuNSc17BnK2L5IEtzjqr+Q=
                    </ds:X509Certificate>
                </ds:X509Data>
            </ds:KeyInfo>
        </md:KeyDescriptor>
    </md:IDPSSODescriptor>
</md:EntityDescriptor>
		EOF
	}
}
`

const testConnectionSAMLConfigUpdate = `
resource "auth0_connection" "my_connection" {
	name           = "Acceptance-Test-SAML-{{.testName}}"
	display_name   = "Acceptance-Test-SAML-{{.testName}}"
	strategy       = "samlp"
	show_as_button = true

	options {
		disable_sign_out         = true
		tenant_domain            = "example.com"
		domain_aliases           = ["example.com", "example.coz"]
		protocol_binding         = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
		signature_algorithm      = "rsa-sha256"
		digest_algorithm         = "sha256"
		entity_id                = "example"
		set_user_root_attributes = "on_first_login"
		metadata_url             = "https://raw.githubusercontent.com/auth0/terraform-provider-auth0/132b28c30dfafbe018db0efe3ce2c98c452d4f9c/test/data/saml_metadata.xml"  # dictates 'sign_in_endpoint' and 'sign_in_endpoint'

		fields_map = jsonencode({
			"name": ["name"]
			"email": ["emailaddress", "nameidentifier"]
			"family_name": "appelido"
		})

		idp_initiated {
			enabled = true
			client_id              = "client_id"
			client_protocol        = "samlp"
			client_authorize_query = "type=code&timeout=60"
		}

		decryption_key {
			key  = "-----BEGIN PRIVATE KEY-----\n...{your updated private key here}...\n-----END PRIVATE KEY-----"
			cert = "-----BEGIN CERTIFICATE-----\n...{your updated public key cert here}...\n-----END CERTIFICATE-----"
		}
	}
}
`

func TestAccConnectionTwitter(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionTwitterConfig, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.twitter", "name", fmt.Sprintf("Acceptance-Test-Twitter-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "strategy", "twitter"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.client_id", "someClientID"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.client_secret", "someClientSecret"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.scopes.#", "0"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.set_user_root_attributes", "on_each_login"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionTwitterConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.twitter", "name", fmt.Sprintf("Acceptance-Test-Twitter-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "strategy", "twitter"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.client_id", "someClientID"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.client_secret", "someClientSecret"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr("auth0_connection.twitter", "options.0.scopes.*", "basic_profile"),
					resource.TestCheckResourceAttr("auth0_connection.twitter", "options.0.set_user_root_attributes", "on_each_login"),
				),
			},
		},
	})
}

const testAccConnectionTwitterConfig = `
resource "auth0_connection" "twitter" {
	name = "Acceptance-Test-Twitter-{{.testName}}"
	strategy = "twitter"
	options {
		client_id = "someClientID"
		client_secret = "someClientSecret"
		set_user_root_attributes = "on_each_login"
	}
}
`

const testAccConnectionTwitterConfigUpdate = `
resource "auth0_connection" "twitter" {
	name = "Acceptance-Test-Twitter-{{.testName}}"
	strategy = "twitter"
	options {
		client_id = "someClientID"
		client_secret = "someClientSecret"
		set_user_root_attributes = "on_each_login"
		scopes = ["basic_profile"]
	}
}
`

func TestAccConnectionPingFederate(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testConnectionPingFederateConfigCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-PingFederate-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "display_name", fmt.Sprintf("Acceptance-Test-PingFederate-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "pingfederate"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "show_as_button", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.#", "1"),
					resource.TestCheckResourceAttrSet("auth0_connection.my_connection", "options.0.signing_cert"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.tenant_domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.ping_federate_base_url", "https://pingfederate.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_in_endpoint", "https://pingfederate.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.domain_aliases.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.domain_aliases.0", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.domain_aliases.1", "example.coz"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.signature_algorithm", "rsa-sha256"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_saml_request", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.digest_algorithm", "sha256"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.icon_url", "https://example.com/logo.svg"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.set_user_root_attributes", "on_first_login"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.0", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.1", "hair_color"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_id", "client_id"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_protocol", "samlp"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_authorize_query", "type=code&timeout=30"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.upstream_params", "{\"screen_name\":{\"alias\":\"login_hint\"}}"),
				),
			},
			{
				Config: acctest.ParseTestName(testConnectionPingFederateConfigUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-PingFederate-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "display_name", fmt.Sprintf("Acceptance-Test-PingFederate-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "pingfederate"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "show_as_button", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.#", "1"),
					resource.TestCheckResourceAttrSet("auth0_connection.my_connection", "options.0.signing_cert"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.tenant_domain", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.ping_federate_base_url", "https://pingfederate.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_in_endpoint", "https://pingfederate.example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.domain_aliases.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.domain_aliases.0", "example.com"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.domain_aliases.1", "example.coz"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.signature_algorithm", "rsa-sha256"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.sign_saml_request", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.digest_algorithm", "sha256"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.icon_url", ""),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.set_user_root_attributes", "on_each_login"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.0", "gender"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.non_persistent_attrs.1", "hair_color"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_id", "client_id"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_protocol", "samlp"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.enabled", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.idp_initiated.0.client_authorize_query", "type=code&timeout=60"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.upstream_params", ""),
				),
			},
		},
	})
}

const testConnectionPingFederateConfigCreate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-PingFederate-{{.testName}}"
	display_name = "Acceptance-Test-PingFederate-{{.testName}}"
	strategy = "pingfederate"
	show_as_button = false
	options {
		signing_cert = <<EOF
-----BEGIN CERTIFICATE-----
MIID6TCCA1ICAQEwDQYJKoZIhvcNAQEFBQAwgYsxCzAJBgNVBAYTAlVTMRMwEQYD
VQQIEwpDYWxpZm9ybmlhMRYwFAYDVQQHEw1TYW4gRnJhbmNpc2NvMRQwEgYDVQQK
EwtHb29nbGUgSW5jLjEMMAoGA1UECxMDRW5nMQwwCgYDVQQDEwNhZ2wxHTAbBgkq
hkiG9w0BCQEWDmFnbEBnb29nbGUuY29tMB4XDTA5MDkwOTIyMDU0M1oXDTEwMDkw
OTIyMDU0M1owajELMAkGA1UEBhMCQVUxEzARBgNVBAgTClNvbWUtU3RhdGUxITAf
BgNVBAoTGEludGVybmV0IFdpZGdpdHMgUHR5IEx0ZDEjMCEGA1UEAxMaZXVyb3Bh
LnNmby5jb3JwLmdvb2dsZS5jb20wggIiMA0GCSqGSIb3DQEBAQUAA4ICDwAwggIK
AoICAQC6pgYt7/EibBDumASF+S0qvqdL/f+nouJw2T1Qc8GmXF/iiUcrsgzh/Fd8
pDhz/T96Qg9IyR4ztuc2MXrmPra+zAuSf5bevFReSqvpIt8Duv0HbDbcqs/XKPfB
uMDe+of7a9GCywvAZ4ZUJcp0thqD9fKTTjUWOBzHY1uNE4RitrhmJCrbBGXbJ249
bvgmb7jgdInH2PU7PT55hujvOoIsQW2osXBFRur4pF1wmVh4W4lTLD6pjfIMUcML
ICHEXEN73PDic8KS3EtNYCwoIld+tpIBjE1QOb1KOyuJBNW6Esw9ALZn7stWdYcE
qAwvv20egN2tEXqj7Q4/1ccyPZc3PQgC3FJ8Be2mtllM+80qf4dAaQ/fWvCtOrQ5
pnfe9juQvCo8Y0VGlFcrSys/MzSg9LJ/24jZVgzQved/Qupsp89wVidwIzjt+WdS
fyWfH0/v1aQLvu5cMYuW//C0W2nlYziL5blETntM8My2ybNARy3ICHxCBv2RNtPI
WQVm+E9/W5rwh2IJR4DHn2LHwUVmT/hHNTdBLl5Uhwr4Wc7JhE7AVqb14pVNz1lr
5jxsp//ncIwftb7mZQ3DF03Yna+jJhpzx8CQoeLT6aQCHyzmH68MrHHT4MALPyUs
Pomjn71GNTtDeWAXibjCgdL6iHACCF6Htbl0zGlG0OAK+bdn0QIDAQABMA0GCSqG
SIb3DQEBBQUAA4GBAOKnQDtqBV24vVqvesL5dnmyFpFPXBn3WdFfwD6DzEb21UVG
5krmJiu+ViipORJPGMkgoL6BjU21XI95VQbun5P8vvg8Z+FnFsvRFY3e1CCzAVQY
ZsUkLw2I7zI/dNlWdB8Xp7v+3w9sX5N3J/WuJ1KOO5m26kRlHQo7EzT3974g
-----END CERTIFICATE-----
EOF
		tenant_domain = "example.com"
		ping_federate_base_url = "https://pingfederate.example.com"
		sign_in_endpoint = "https://pingfederate.example.com"
		domain_aliases = ["example.com", "example.coz"]
		signature_algorithm = "rsa-sha256"
		sign_saml_request = false
		digest_algorithm = "sha256"
		icon_url = "https://example.com/logo.svg"
		set_user_root_attributes = "on_first_login"
		non_persistent_attrs = ["gender","hair_color"]
		upstream_params = jsonencode({
			"screen_name": {
				"alias": "login_hint"
			}
		})
		idp_initiated {
			enabled = true
			client_id = "client_id"
			client_protocol = "samlp"
			client_authorize_query = "type=code&timeout=30"
		}
	}
}
`

const testConnectionPingFederateConfigUpdate = `
resource "auth0_connection" "my_connection" {
	name = "Acceptance-Test-PingFederate-{{.testName}}"
	display_name = "Acceptance-Test-PingFederate-{{.testName}}"
	strategy = "pingfederate"
	show_as_button = true
	options {
		signing_cert = <<EOF
-----BEGIN CERTIFICATE-----
MIID6TCCA1ICAQEwDQYJKoZIhvcNAQEFBQAwgYsxCzAJBgNVBAYTAlVTMRMwEQYD
VQQIEwpDYWxpZm9ybmlhMRYwFAYDVQQHEw1TYW4gRnJhbmNpc2NvMRQwEgYDVQQK
EwtHb29nbGUgSW5jLjEMMAoGA1UECxMDRW5nMQwwCgYDVQQDEwNhZ2wxHTAbBgkq
hkiG9w0BCQEWDmFnbEBnb29nbGUuY29tMB4XDTA5MDkwOTIyMDU0M1oXDTEwMDkw
OTIyMDU0M1owajELMAkGA1UEBhMCQVUxEzARBgNVBAgTClNvbWUtU3RhdGUxITAf
BgNVBAoTGEludGVybmV0IFdpZGdpdHMgUHR5IEx0ZDEjMCEGA1UEAxMaZXVyb3Bh
LnNmby5jb3JwLmdvb2dsZS5jb20wggIiMA0GCSqGSIb3DQEBAQUAA4ICDwAwggIK
AoICAQC6pgYt7/EibBDumASF+S0qvqdL/f+nouJw2T1Qc8GmXF/iiUcrsgzh/Fd8
pDhz/T96Qg9IyR4ztuc2MXrmPra+zAuSf5bevFReSqvpIt8Duv0HbDbcqs/XKPfB
uMDe+of7a9GCywvAZ4ZUJcp0thqD9fKTTjUWOBzHY1uNE4RitrhmJCrbBGXbJ249
bvgmb7jgdInH2PU7PT55hujvOoIsQW2osXBFRur4pF1wmVh4W4lTLD6pjfIMUcML
ICHEXEN73PDic8KS3EtNYCwoIld+tpIBjE1QOb1KOyuJBNW6Esw9ALZn7stWdYcE
qAwvv20egN2tEXqj7Q4/1ccyPZc3PQgC3FJ8Be2mtllM+80qf4dAaQ/fWvCtOrQ5
pnfe9juQvCo8Y0VGlFcrSys/MzSg9LJ/24jZVgzQved/Qupsp89wVidwIzjt+WdS
fyWfH0/v1aQLvu5cMYuW//C0W2nlYziL5blETntM8My2ybNARy3ICHxCBv2RNtPI
WQVm+E9/W5rwh2IJR4DHn2LHwUVmT/hHNTdBLl5Uhwr4Wc7JhE7AVqb14pVNz1lr
5jxsp//ncIwftb7mZQ3DF03Yna+jJhpzx8CQoeLT6aQCHyzmH68MrHHT4MALPyUs
Pomjn71GNTtDeWAXibjCgdL6iHACCF6Htbl0zGlG0OAK+bdn0QIDAQABMA0GCSqG
SIb3DQEBBQUAA4GBAOKnQDtqBV24vVqvesL5dnmyFpFPXBn3WdFfwD6DzEb21UVG
5krmJiu+ViipORJPGMkgoL6BjU21XI95VQbun5P8vvg8Z+FnFsvRFY3e1CCzAVQY
ZsUkLw2I7zI/dNlWdB8Xp7v+3w9sX5N3J/WuJ1KOO5m26kRlHQo7EzT3974g
-----END CERTIFICATE-----
EOF
		tenant_domain = "example.com"
		ping_federate_base_url = "https://pingfederate.example.com"
		sign_in_endpoint = "https://pingfederate.example.com"
		domain_aliases = ["example.com", "example.coz"]
		signature_algorithm = "rsa-sha256"
		sign_saml_request = true
		digest_algorithm = "sha256"
		set_user_root_attributes = "on_each_login"
		non_persistent_attrs = ["gender","hair_color"]
		idp_initiated {
			enabled = true
			client_id = "client_id"
			client_protocol = "samlp"
			client_authorize_query = "type=code&timeout=60"
		}
	}
}
`

const testAccConnectionUniversalPasswordHash = `
resource "auth0_action" "action_hash" {
	name = "PasswordHashAction"
	deploy = true
	runtime = "node22"
	supported_triggers {
		id = "password-hash-migration"
		version = "v1"
	}
	code = <<-EOT
	exports.onContinuePostLogin = async (event, api) => {
		console.log("foo")
	};"
	EOT
}

resource "auth0_connection" "PasswordHash" {
	name = "PasswordHashConn"
	strategy = "auth0"
	options {
		custom_password_hash {
			action_id = auth0_action.action_hash.id
		}
	}
}
`

func TestAccConnectionPasswordOptions(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionPasswordOptionsCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "name", fmt.Sprintf("Acceptance-Test-Connection-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.brute_force_protection", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.#", "1"),
					// Complexity.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.min_length", "12"),
					// Profile_data.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.profile_data.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.profile_data.0.blocked_fields.#", "4"),
					// History.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.history.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.history.0.size", "5"),
					// Dictionary.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.dictionary.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.dictionary.0.default", "en_100k"),
				),
			},
			{
				// Update an unrelated field while populating every password_options
				// sub-field to verify the PATCH round-trips all values.
				Config: acctest.ParseTestName(testAccConnectionPasswordOptionsUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.brute_force_protection", "false"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.#", "1"),
					// Complexity (all fields).
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.min_length", "14"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.character_types.#", "4"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.character_type_rule", "three_of_four"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.identical_characters", "block"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.sequential_characters", "block"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.complexity.0.max_length_exceeded", "truncate"),
					// Profile_data.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.profile_data.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.profile_data.0.blocked_fields.#", "4"),
					// History.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.history.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.history.0.size", "8"),
					// Dictionary.
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.dictionary.0.active", "true"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.dictionary.0.default", "en_10k"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.password_options.0.dictionary.0.custom.#", "2"),
				),
			},
		},
	})
}

const testAccConnectionPasswordOptionsCreate = `
resource "auth0_connection" "my_connection" {
	name     = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"

	options {
		brute_force_protection = true
		password_options {
			profile_data {
				active = true
				blocked_fields = ["name","username","nickname","email"]
			}
			complexity {
				min_length = 12
			}
			history {
				active = true
				size   = 5
			}
			dictionary {
				active = true
				default = "en_100k"
			}
		}
	}
}
`

const testAccConnectionPasswordOptionsUpdate = `
resource "auth0_connection" "my_connection" {
	name     = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"

	options {
		brute_force_protection = false
		password_options {
			complexity {
				min_length            = 14
				character_types       = ["uppercase", "lowercase", "number", "special"]
				character_type_rule   = "three_of_four"
				identical_characters  = "block"
				sequential_characters = "block"
				max_length_exceeded   = "truncate"
			}
			profile_data {
				active         = true
				blocked_fields = ["name", "username", "nickname", "email"]
			}
			history {
				active = true
				size   = 8
			}
			dictionary {
				active  = true
				default = "en_10k"
				custom  = ["company-name", "product-name"]
			}
		}
	}
}
`

func TestAccConnectionPasswordHash(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: testAccConnectionUniversalPasswordHash,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"auth0_action.action_hash",
						"name",
						"PasswordHashAction",
					),
					resource.TestCheckResourceAttr("auth0_action.action_hash", "deploy", "true"),
					resource.TestCheckResourceAttr("auth0_action.action_hash", "runtime", "node22"),
					resource.TestCheckResourceAttr("auth0_action.action_hash", "supported_triggers.#", "1"),
					resource.TestCheckResourceAttr("auth0_action.action_hash", "supported_triggers.0.id", "password-hash-migration"),
					resource.TestCheckResourceAttr("auth0_action.action_hash", "supported_triggers.0.version", "v1"),
					resource.TestCheckResourceAttrSet("auth0_action.action_hash", "code"),
					resource.TestCheckResourceAttr(
						"auth0_connection.PasswordHash",
						"name",
						"PasswordHashConn",
					),
					resource.TestCheckResourceAttr("auth0_connection.PasswordHash", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.PasswordHash", "options.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.PasswordHash", "options.0.custom_password_hash.#", "1"),
					resource.TestCheckResourceAttrSet("auth0_connection.PasswordHash", "options.0.custom_password_hash.0.action_id"),
					resource.TestCheckResourceAttrPair(
						"auth0_connection.PasswordHash",
						"options.0.custom_password_hash.0.action_id",
						"auth0_action.action_hash",
						"id",
					),
				),
			},
		},
	})
}

const testAccConnectionCrossAppAccessResourceAppEnabled = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-XAA-{{.testName}}"
	strategy = "oidc"
	options {
		client_id     = "123456"
		client_secret = "123456"
		type          = "back_channel"
		issuer        = "https://api.login.yahoo.com"
		jwks_uri      = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url = "https://api.login.yahoo.com/.well-known/openid-configuration"
		scopes        = ["openid", "profile"]
	}

	cross_app_access_resource_app {
		status = "enabled"
	}
}
`

const testAccConnectionCrossAppAccessResourceAppDisabled = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-XAA-{{.testName}}"
	strategy = "oidc"
	options {
		client_id     = "123456"
		client_secret = "123456"
		type          = "back_channel"
		issuer        = "https://api.login.yahoo.com"
		jwks_uri      = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url = "https://api.login.yahoo.com/.well-known/openid-configuration"
		scopes        = ["openid", "profile"]
	}

	cross_app_access_resource_app {
		status = "disabled"
	}
}
`

const testAccConnectionCrossAppAccessResourceAppRemoved = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-XAA-{{.testName}}"
	strategy = "oidc"
	options {
		client_id     = "123456"
		client_secret = "123456"
		type          = "back_channel"
		issuer        = "https://api.login.yahoo.com"
		jwks_uri      = "https://api.login.yahoo.com/openid/v1/certs"
		discovery_url = "https://api.login.yahoo.com/.well-known/openid-configuration"
		scopes        = ["openid", "profile"]
	}
}
`

func TestAccConnectionCrossAppAccessResourceApp(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionCrossAppAccessResourceAppEnabled, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "name", fmt.Sprintf("Acceptance-Test-XAA-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "strategy", "oidc"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_resource_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_resource_app.0.status", "enabled"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionCrossAppAccessResourceAppDisabled, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_resource_app.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_resource_app.0.status", "disabled"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionCrossAppAccessResourceAppRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "cross_app_access_resource_app.#", "0"),
				),
			},
		},
	})
}

// testAccConnectionSAMLOIDCMetadata mirrors the validated CN_SAML2 audit case: a SAML
// connection acting as a Cross App Access resource application, with the OIDC discovery
// document uploaded directly via oidc_metadata (no discovery_url). When discovery_url is
// absent the API preserves the uploaded document verbatim, so the value round-trips and
// the plan stays empty.
const testAccConnectionSAMLOIDCMetadata = `
resource "auth0_connection" "saml" {
	name     = "Acceptance-Test-OIDCMeta-{{.testName}}"
	strategy = "samlp"
	options {
		sign_in_endpoint = "https://saml.example.com/sso"
		signing_cert     = <<EOF
-----BEGIN CERTIFICATE-----
MIIDCzCCAfOgAwIBAgIUCdRoetBaO+Fr+NdcNdtnL0slU0swDQYJKoZIhvcNAQEL
BQAwFTETMBEGA1UEAwwKZXhhbXBsZS5jbzAeFw0yNjA3MjMxMDQyMjZaFw0zNjA3
MjAxMDQyMjZaMBUxEzARBgNVBAMMCmV4YW1wbGUuY28wggEiMA0GCSqGSIb3DQEB
AQUAA4IBDwAwggEKAoIBAQCvkWF+EDRDxldOx5rqvecWO1fDElU3qEArKzs05vSK
V4wyndGBLtGcmPNMM3rftyHquGQHjFyxo9lv91xBSTv8vxPox6WbtcoDxRbItyco
dfhp1cst6D2e7/HC6lttMeCH6lyN7VBWzz8+j7EKe7aW7x23f0WQFU5VbScgxnBY
6terHOUdHSdS57YrCvyWXPtuQ1J9eJOuLsntRKtTorqWf833IYPC9UJQFWcj3H+A
T1qayQFpCCcGTi8AY1QWb6soSqu31D1ntr5xQBygkZN2hqAHuoZvJce0ZKuOu57a
33Zc6eniuVO51zgUlG+sW/g9tQyzLw/isIni9Uv1WphrAgMBAAGjUzBRMB0GA1Ud
DgQWBBQl3+X4u7aRQRaRpPPMO2gypy6uPzAfBgNVHSMEGDAWgBQl3+X4u7aRQRaR
pPPMO2gypy6uPzAPBgNVHRMBAf8EBTADAQH/MA0GCSqGSIb3DQEBCwUAA4IBAQBt
/MuP34GNq+orLEwDqBzDRQK0Ty4jSOM5ZGfdSBHZhypHWUcvQdGNkxeK9cu8WJC/
8ulovvgnKyWVzVKezdhpCmNInldsuxWC2I9Wu0LB3Jr203BPFNcpAFE6c+aT6ASd
GtuQ6kElsyfcwCJvIr9RzP2DSPftwCRgqTriJCLRmYf71eV5OFvhkCVQPU1H2Giw
V1oF1EfQM54000xuVEUlhFlFQHmHmRfeX1Aqir8cXGefdxr3t6bAM3PgM93e/dET
qzsMQBATo8yKgrirPzmNc5bxfhKS+3fpQOFON+tqsgnXnb9Hksd7zJ52TM5w3RyZ
/OY2k3sWyAuCKbX1Em/h
-----END CERTIFICATE-----
EOF

		oidc_metadata = jsonencode({
			issuer                                = "https://idp.apitest-xaa.example.com"
			jwks_uri                              = "https://idp.apitest-xaa.example.com/jwks"
			authorization_endpoint                = "https://idp.apitest-xaa.example.com/authorize"
			token_endpoint                        = "https://idp.apitest-xaa.example.com/token"
			response_types_supported              = ["code"]
			subject_types_supported               = ["public"]
			id_token_signing_alg_values_supported = ["RS256"]
		})
	}

	cross_app_access_resource_app {
		status = "enabled"
	}
}
`

func TestAccConnectionOIDCMetadata(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionSAMLOIDCMetadata, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "name", fmt.Sprintf("Acceptance-Test-OIDCMeta-%s", t.Name())),
					resource.TestCheckResourceAttr("auth0_connection.saml", "strategy", "samlp"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "cross_app_access_resource_app.0.status", "enabled"),
					resource.TestCheckResourceAttrSet("auth0_connection.saml", "options.0.oidc_metadata"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.oidc_metadata", "{\"authorization_endpoint\":\"https://idp.apitest-xaa.example.com/authorize\",\"id_token_signing_alg_values_supported\":[\"RS256\"],\"issuer\":\"https://idp.apitest-xaa.example.com\",\"jwks_uri\":\"https://idp.apitest-xaa.example.com/jwks\",\"response_types_supported\":[\"code\"],\"subject_types_supported\":[\"public\"],\"token_endpoint\":\"https://idp.apitest-xaa.example.com/token\"}"),
				),
			},
		},
	})
}

// checkOIDCMetadataKey asserts one key of the stored discovery document. OIDC and Okta
// avoid the exact-string check the SAML test uses because key order is not guaranteed
// once the document round-trips through the API.
func checkOIDCMetadataKey(resourceName, key string, expected interface{}) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceName, "options.0.oidc_metadata", func(value string) error {
		var document map[string]interface{}
		if err := json.Unmarshal([]byte(value), &document); err != nil {
			return fmt.Errorf("oidc_metadata is not valid JSON: %w", err)
		}

		actual, ok := document[key]
		if !ok {
			return fmt.Errorf("oidc_metadata is missing key %q", key)
		}

		if !reflect.DeepEqual(actual, expected) {
			return fmt.Errorf("oidc_metadata[%q] = %v, want %v", key, actual, expected)
		}

		return nil
	})
}

// checkOIDCMetadataLacksKey asserts a key is absent from the stored document. Used for the
// server defaults the configuration never wrote: flatten strips them so that editing some
// other key does not also render them as removals in the plan.
func checkOIDCMetadataLacksKey(resourceName, key string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceName, "options.0.oidc_metadata", func(value string) error {
		var document map[string]interface{}
		if err := json.Unmarshal([]byte(value), &document); err != nil {
			return fmt.Errorf("oidc_metadata is not valid JSON: %w", err)
		}

		if actual, ok := document[key]; ok {
			return fmt.Errorf("oidc_metadata unexpectedly holds key %q = %v", key, actual)
		}

		return nil
	})
}

// testAccConnectionOIDCWithOIDCMetadata mirrors the validated PF1b audit case: an oidc
// connection with the discovery document uploaded directly. Note options.scope is sent as
// a space-delimited string built from the scopes set, and authorization_endpoint is
// required on POST regardless of the uploaded document.
const testAccConnectionOIDCWithOIDCMetadata = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDCMeta-OIDC-{{.testName}}"
	strategy = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://idp.oidcmeta.example.com"
		jwks_uri               = "https://idp.oidcmeta.example.com/jwks"
		token_endpoint         = "https://idp.oidcmeta.example.com/token"
		authorization_endpoint = "https://idp.oidcmeta.example.com/authorize"
		scopes                 = [ "openid", "profile" ]

		oidc_metadata = jsonencode({
			issuer                                = "https://idp.oidcmeta.example.com"
			jwks_uri                              = "https://idp.oidcmeta.example.com/jwks"
			authorization_endpoint                = "https://idp.oidcmeta.example.com/authorize"
			token_endpoint                        = "https://idp.oidcmeta.example.com/token"
			response_types_supported              = ["code"]
			subject_types_supported               = ["public"]
			id_token_signing_alg_values_supported = ["RS256"]
		})
	}
}
`

// testAccConnectionOIDCWithOIDCMetadataUpdate adds a key, proving updates reach the API.
const testAccConnectionOIDCWithOIDCMetadataUpdate = `
resource "auth0_connection" "oidc" {
	name     = "Acceptance-Test-OIDCMeta-OIDC-{{.testName}}"
	strategy = "oidc"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		type                   = "back_channel"
		issuer                 = "https://idp.oidcmeta.example.com"
		jwks_uri               = "https://idp.oidcmeta.example.com/jwks"
		token_endpoint         = "https://idp.oidcmeta.example.com/token"
		authorization_endpoint = "https://idp.oidcmeta.example.com/authorize"
		scopes                 = [ "openid", "profile" ]

		oidc_metadata = jsonencode({
			issuer                                = "https://idp.oidcmeta.example.com"
			jwks_uri                              = "https://idp.oidcmeta.example.com/jwks"
			authorization_endpoint                = "https://idp.oidcmeta.example.com/authorize"
			token_endpoint                        = "https://idp.oidcmeta.example.com/token"
			end_session_endpoint                  = "https://idp.oidcmeta.example.com/logout"
			response_types_supported              = ["code"]
			subject_types_supported               = ["public"]
			id_token_signing_alg_values_supported = ["RS256"]
			claims_parameter_supported            = true
		})
	}
}
`

func TestAccConnectionOIDCMetadataOnOIDC(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCWithOIDCMetadata, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.oidc", "strategy", "oidc"),
					resource.TestCheckResourceAttrSet("auth0_connection.oidc", "options.0.oidc_metadata"),
					checkOIDCMetadataKey("auth0_connection.oidc", "issuer", "https://idp.oidcmeta.example.com"),
					checkOIDCMetadataKey("auth0_connection.oidc", "token_endpoint", "https://idp.oidcmeta.example.com/token"),
					checkOIDCMetadataKey("auth0_connection.oidc", "response_types_supported", []interface{}{"code"}),
					// The API defaults these four in, but the config never wrote them, so
					// flatten keeps them out of state. Without this, editing any other key
					// would render all four as removals in the plan.
					checkOIDCMetadataLacksKey("auth0_connection.oidc", "claims_parameter_supported"),
					checkOIDCMetadataLacksKey("auth0_connection.oidc", "request_parameter_supported"),
					checkOIDCMetadataLacksKey("auth0_connection.oidc", "request_uri_parameter_supported"),
					checkOIDCMetadataLacksKey("auth0_connection.oidc", "require_request_uri_registration"),
				),
			},
			{
				// Guards the perpetual diff: a config that omits the defaults has to plan clean.
				Config:   acctest.ParseTestName(testAccConnectionOIDCWithOIDCMetadata, t.Name()),
				PlanOnly: true,
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOIDCWithOIDCMetadataUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					checkOIDCMetadataKey("auth0_connection.oidc", "end_session_endpoint", "https://idp.oidcmeta.example.com/logout"),
					// Explicitly set to true, so it must not be suppressed back to the default.
					checkOIDCMetadataKey("auth0_connection.oidc", "claims_parameter_supported", true),
					// Still absent: setting one default must not pull in the other three.
					checkOIDCMetadataLacksKey("auth0_connection.oidc", "request_parameter_supported"),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccConnectionOIDCWithOIDCMetadataUpdate, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

// testAccConnectionOktaWithOIDCMetadata mirrors the validated PF2 audit case. The fake
// domain is deliberate: on okta, supplying oidc_metadata is what makes the API skip live
// discovery, so an unreachable domain is accepted only because this field is present.
const testAccConnectionOktaWithOIDCMetadata = `
resource "auth0_connection" "okta" {
	name     = "Acceptance-Test-OIDCMeta-Okta-{{.testName}}"
	strategy = "okta"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		domain                 = "oidcmeta.okta.com"
		type                   = "back_channel"
		issuer                 = "https://oidcmeta.okta.com"
		jwks_uri               = "https://oidcmeta.okta.com/oauth2/v1/keys"
		token_endpoint         = "https://oidcmeta.okta.com/oauth2/v1/token"
		userinfo_endpoint      = "https://oidcmeta.okta.com/oauth2/v1/userinfo"
		authorization_endpoint = "https://oidcmeta.okta.com/oauth2/v1/authorize"
		scopes                 = [ "openid", "profile", "email" ]

		oidc_metadata = jsonencode({
			issuer                                = "https://oidcmeta.okta.com"
			jwks_uri                              = "https://oidcmeta.okta.com/oauth2/v1/keys"
			authorization_endpoint                = "https://oidcmeta.okta.com/oauth2/v1/authorize"
			token_endpoint                        = "https://oidcmeta.okta.com/oauth2/v1/token"
			response_types_supported              = ["code"]
			subject_types_supported               = ["public"]
			id_token_signing_alg_values_supported = ["RS256"]
		})
	}
}
`

// testAccConnectionOktaWithOIDCMetadataUpdate drops a key. The API replaces the document
// wholesale rather than merging, so the key must disappear from state.
const testAccConnectionOktaWithOIDCMetadataUpdate = `
resource "auth0_connection" "okta" {
	name     = "Acceptance-Test-OIDCMeta-Okta-{{.testName}}"
	strategy = "okta"
	options {
		client_id              = "123456"
		client_secret          = "123456"
		domain                 = "oidcmeta.okta.com"
		type                   = "back_channel"
		issuer                 = "https://oidcmeta.okta.com"
		jwks_uri               = "https://oidcmeta.okta.com/oauth2/v1/keys"
		token_endpoint         = "https://oidcmeta.okta.com/oauth2/v1/token"
		userinfo_endpoint      = "https://oidcmeta.okta.com/oauth2/v1/userinfo"
		authorization_endpoint = "https://oidcmeta.okta.com/oauth2/v1/authorize"
		scopes                 = [ "openid", "profile", "email" ]

		oidc_metadata = jsonencode({
			issuer                                = "https://oidcmeta.okta.com"
			jwks_uri                              = "https://oidcmeta.okta.com/oauth2/v1/keys"
			authorization_endpoint                = "https://oidcmeta.okta.com/oauth2/v1/authorize"
			token_endpoint                        = "https://oidcmeta.okta.com/oauth2/v1/token"
			response_types_supported              = ["code"]
			subject_types_supported               = ["public"]
			id_token_signing_alg_values_supported = ["RS256", "PS256"]
		})
	}
}
`

func TestAccConnectionOIDCMetadataOnOkta(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionOktaWithOIDCMetadata, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.okta", "strategy", "okta"),
					resource.TestCheckResourceAttrSet("auth0_connection.okta", "options.0.oidc_metadata"),
					checkOIDCMetadataKey("auth0_connection.okta", "issuer", "https://oidcmeta.okta.com"),
					checkOIDCMetadataKey("auth0_connection.okta", "jwks_uri", "https://oidcmeta.okta.com/oauth2/v1/keys"),
					checkOIDCMetadataKey("auth0_connection.okta", "id_token_signing_alg_values_supported", []interface{}{"RS256"}),
					// Defaulted in by the API, never written by the config, so kept out of state.
					checkOIDCMetadataLacksKey("auth0_connection.okta", "claims_parameter_supported"),
					checkOIDCMetadataLacksKey("auth0_connection.okta", "request_parameter_supported"),
					checkOIDCMetadataLacksKey("auth0_connection.okta", "request_uri_parameter_supported"),
					checkOIDCMetadataLacksKey("auth0_connection.okta", "require_request_uri_registration"),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccConnectionOktaWithOIDCMetadata, t.Name()),
				PlanOnly: true,
			},
			{
				Config: acctest.ParseTestName(testAccConnectionOktaWithOIDCMetadataUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					checkOIDCMetadataKey("auth0_connection.okta", "id_token_signing_alg_values_supported", []interface{}{"RS256", "PS256"}),
				),
			},
			{
				Config:   acctest.ParseTestName(testAccConnectionOktaWithOIDCMetadataUpdate, t.Name()),
				PlanOnly: true,
			},
		},
	})
}

// TestAccConnectionClientSecretWriteOnlyValidation covers the plan-time schema constraints.
// Apply/rotation/flatten behaviour is unit-tested; an apply-based test is avoided because the
// harness's post-apply non-refresh plan trips on terraform-plugin-sdk#1612, which does not
// affect real usage.
func TestAccConnectionClientSecretWriteOnlyValidation(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccConnectionClientSecretWOConflicts, t.Name()),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?i)conflicts with`),
			},
			{
				Config:      acctest.ParseTestName(testAccConnectionClientSecretWOMissingVersion, t.Name()),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`options_client_secret_wo_version`),
			},
		},
	})
}

const testAccConnectionClientSecretWOConflicts = `
resource "auth0_connection" "oidc_wo_val" {
	name     = "Acceptance-Test-OIDC-WO-Val-{{.testName}}"
	strategy = "oidc"

	options_client_secret_wo         = "wo-secret"
	options_client_secret_wo_version = 1

	options {
		client_id     = "123456"
		client_secret = "legacy-secret"
		type          = "back_channel"
		issuer        = "https://api.login.yahoo.com"
		jwks_uri      = "https://api.login.yahoo.com/openid/v1/certs"
	}
}
`

const testAccConnectionClientSecretWOMissingVersion = `
resource "auth0_connection" "oidc_wo_val" {
	name     = "Acceptance-Test-OIDC-WO-Val-{{.testName}}"
	strategy = "oidc"

	options_client_secret_wo = "wo-secret"

	options {
		client_id = "123456"
		type      = "back_channel"
		issuer    = "https://api.login.yahoo.com"
		jwks_uri  = "https://api.login.yahoo.com/openid/v1/certs"
	}
}
`

// The API removes assertion_decryption_settings when a PATCH sends options without it.
// These steps check that the value is kept when the block is not in the configuration.
func TestAccConnectionSAMLAssertionDecryptionSettings(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionSAMLAssertionDecryptionSettingsOmitted("create"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "display_name", "Acceptance-Test-SAML-ADS-create"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_profile", "v2026-1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionSAMLAssertionDecryptionSettingsOmitted("update"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "display_name", "Acceptance-Test-SAML-ADS-update"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_profile", "v2026-1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionSAMLAssertionDecryptionSettingsWithExceptions, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_profile", "v2026-1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.0", "http://www.w3.org/2001/04/xmlenc#tripledes-cbc"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.1", "http://www.w3.org/2001/04/xmlenc#aes128-cbc"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionSAMLAssertionDecryptionSettingsOmitted("removed"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "display_name", "Acceptance-Test-SAML-ADS-removed"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "2"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.0", "http://www.w3.org/2001/04/xmlenc#tripledes-cbc"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.1", "http://www.w3.org/2001/04/xmlenc#aes128-cbc"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionSAMLAssertionDecryptionSettingsProfileOnly, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_profile", "v2026-1"),
					resource.TestCheckResourceAttr("auth0_connection.saml", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "0"),
				),
			},
		},
	})
}

func TestAccConnectionPingFederateAssertionDecryptionSettings(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionPingFederateAssertionDecryptionSettingsOmitted("create"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.0.algorithm_profile", "v2026-1"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "0"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionPingFederateAssertionDecryptionSettingsWithExceptions, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.0.algorithm_exceptions.0", "http://www.w3.org/2001/04/xmlenc#tripledes-cbc"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccConnectionPingFederateAssertionDecryptionSettingsOmitted("removed"), t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "display_name", "Acceptance-Test-PingFederate-ADS-removed"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.0.algorithm_exceptions.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.pingfederate", "options.0.assertion_decryption_settings.0.algorithm_exceptions.0", "http://www.w3.org/2001/04/xmlenc#tripledes-cbc"),
				),
			},
		},
	})
}

const testAccConnectionAssertionDecryptionSettingsSigningCert = `
		signing_cert = <<EOF
-----BEGIN CERTIFICATE-----
MIID6TCCA1ICAQEwDQYJKoZIhvcNAQEFBQAwgYsxCzAJBgNVBAYTAlVTMRMwEQYD
VQQIEwpDYWxpZm9ybmlhMRYwFAYDVQQHEw1TYW4gRnJhbmNpc2NvMRQwEgYDVQQK
EwtHb29nbGUgSW5jLjEMMAoGA1UECxMDRW5nMQwwCgYDVQQDEwNhZ2wxHTAbBgkq
hkiG9w0BCQEWDmFnbEBnb29nbGUuY29tMB4XDTA5MDkwOTIyMDU0M1oXDTEwMDkw
OTIyMDU0M1owajELMAkGA1UEBhMCQVUxEzARBgNVBAgTClNvbWUtU3RhdGUxITAf
BgNVBAoTGEludGVybmV0IFdpZGdpdHMgUHR5IEx0ZDEjMCEGA1UEAxMaZXVyb3Bh
LnNmby5jb3JwLmdvb2dsZS5jb20wggIiMA0GCSqGSIb3DQEBAQUAA4ICDwAwggIK
AoICAQC6pgYt7/EibBDumASF+S0qvqdL/f+nouJw2T1Qc8GmXF/iiUcrsgzh/Fd8
pDhz/T96Qg9IyR4ztuc2MXrmPra+zAuSf5bevFReSqvpIt8Duv0HbDbcqs/XKPfB
uMDe+of7a9GCywvAZ4ZUJcp0thqD9fKTTjUWOBzHY1uNE4RitrhmJCrbBGXbJ249
bvgmb7jgdInH2PU7PT55hujvOoIsQW2osXBFRur4pF1wmVh4W4lTLD6pjfIMUcML
ICHEXEN73PDic8KS3EtNYCwoIld+tpIBjE1QOb1KOyuJBNW6Esw9ALZn7stWdYcE
qAwvv20egN2tEXqj7Q4/1ccyPZc3PQgC3FJ8Be2mtllM+80qf4dAaQ/fWvCtOrQ5
pnfe9juQvCo8Y0VGlFcrSys/MzSg9LJ/24jZVgzQved/Qupsp89wVidwIzjt+WdS
fyWfH0/v1aQLvu5cMYuW//C0W2nlYziL5blETntM8My2ybNARy3ICHxCBv2RNtPI
WQVm+E9/W5rwh2IJR4DHn2LHwUVmT/hHNTdBLl5Uhwr4Wc7JhE7AVqb14pVNz1lr
5jxsp//ncIwftb7mZQ3DF03Yna+jJhpzx8CQoeLT6aQCHyzmH68MrHHT4MALPyUs
Pomjn71GNTtDeWAXibjCgdL6iHACCF6Htbl0zGlG0OAK+bdn0QIDAQABMA0GCSqG
SIb3DQEBBQUAA4GBAOKnQDtqBV24vVqvesL5dnmyFpFPXBn3WdFfwD6DzEb21UVG
5krmJiu+ViipORJPGMkgoL6BjU21XI95VQbun5P8vvg8Z+FnFsvRFY3e1CCzAVQY
ZsUkLw2I7zI/dNlWdB8Xp7v+3w9sX5N3J/WuJ1KOO5m26kRlHQo7EzT3974g
-----END CERTIFICATE-----
EOF
`

func testAccConnectionSAMLAssertionDecryptionSettingsOmitted(displayNameSuffix string) string {
	return `
resource "auth0_connection" "saml" {
	name         = "Acceptance-Test-SAML-ADS-{{.testName}}"
	display_name = "Acceptance-Test-SAML-ADS-` + displayNameSuffix + `"
	strategy     = "samlp"
	options {
` + testAccConnectionAssertionDecryptionSettingsSigningCert + `
		sign_in_endpoint = "https://saml.provider/sign_in"
	}
}
`
}

const testAccConnectionSAMLAssertionDecryptionSettingsWithExceptions = `
resource "auth0_connection" "saml" {
	name         = "Acceptance-Test-SAML-ADS-{{.testName}}"
	display_name = "Acceptance-Test-SAML-ADS-update"
	strategy     = "samlp"
	options {
` + testAccConnectionAssertionDecryptionSettingsSigningCert + `
		sign_in_endpoint = "https://saml.provider/sign_in"
		assertion_decryption_settings {
			algorithm_profile    = "v2026-1"
			algorithm_exceptions = [
				"http://www.w3.org/2001/04/xmlenc#tripledes-cbc",
				"http://www.w3.org/2001/04/xmlenc#aes128-cbc",
			]
		}
	}
}
`

const testAccConnectionSAMLAssertionDecryptionSettingsProfileOnly = `
resource "auth0_connection" "saml" {
	name         = "Acceptance-Test-SAML-ADS-{{.testName}}"
	display_name = "Acceptance-Test-SAML-ADS-removed"
	strategy     = "samlp"
	options {
` + testAccConnectionAssertionDecryptionSettingsSigningCert + `
		sign_in_endpoint = "https://saml.provider/sign_in"
		assertion_decryption_settings {
			algorithm_profile = "v2026-1"
		}
	}
}
`

func testAccConnectionPingFederateAssertionDecryptionSettingsOmitted(displayNameSuffix string) string {
	return `
resource "auth0_connection" "pingfederate" {
	name         = "Acceptance-Test-PingFederate-ADS-{{.testName}}"
	display_name = "Acceptance-Test-PingFederate-ADS-` + displayNameSuffix + `"
	strategy     = "pingfederate"
	options {
` + testAccConnectionAssertionDecryptionSettingsSigningCert + `
		ping_federate_base_url = "https://pingfederate.example.com"
		idp_initiated {
			enabled                = true
			client_id              = "client_id"
			client_protocol        = "samlp"
			client_authorize_query = "type=code&timeout=30"
		}
	}
}
`
}

const testAccConnectionPingFederateAssertionDecryptionSettingsWithExceptions = `
resource "auth0_connection" "pingfederate" {
	name         = "Acceptance-Test-PingFederate-ADS-{{.testName}}"
	display_name = "Acceptance-Test-PingFederate-ADS-create"
	strategy     = "pingfederate"
	options {
` + testAccConnectionAssertionDecryptionSettingsSigningCert + `
		ping_federate_base_url = "https://pingfederate.example.com"
		idp_initiated {
			enabled                = true
			client_id              = "client_id"
			client_protocol        = "samlp"
			client_authorize_query = "type=code&timeout=30"
		}
		assertion_decryption_settings {
			algorithm_profile    = "v2026-1"
			algorithm_exceptions = ["http://www.w3.org/2001/04/xmlenc#tripledes-cbc"]
		}
	}
}
`

const testAccConnectionOTPSettingsBothChannels = `
resource "auth0_connection" "my_connection" {
	name     = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"
	options {
		otp_settings {
			email {
				otp_length = 8
				otp_expiry = 600
			}
			phone {
				otp_length = 6
				otp_expiry = 900
			}
		}
	}
}
`

const testAccConnectionOTPSettingsEmailOnly = `
resource "auth0_connection" "my_connection" {
	name     = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"
	options {
		otp_settings {
			email {
				otp_length = 7
				otp_expiry = 600
			}
		}
	}
}
`

const testAccConnectionOTPSettingsRemoved = `
resource "auth0_connection" "my_connection" {
	name     = "Acceptance-Test-Connection-{{.testName}}"
	strategy = "auth0"
	options {
	}
}
`

func TestAccConnectionOTPSettings(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccConnectionOTPSettingsBothChannels, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "strategy", "auth0"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.email.0.otp_length", "8"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.email.0.otp_expiry", "600"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.phone.0.otp_length", "6"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.phone.0.otp_expiry", "900"),
				),
			},
			{
				// The otp_settings round-trips through import unchanged.
				Config:            acctest.ParseTestName(testAccConnectionOTPSettingsBothChannels, t.Name()),
				ResourceName:      "auth0_connection.my_connection",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Full-replace (F1): dropping the phone channel and changing email
				// removes phone entirely rather than merging.
				Config: acctest.ParseTestName(testAccConnectionOTPSettingsEmailOnly, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.#", "1"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.email.0.otp_length", "7"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.email.0.otp_expiry", "600"),
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.0.phone.#", "0"),
				),
			},
			{
				// Removing the block entirely clears otp_settings from options.
				Config: acctest.ParseTestName(testAccConnectionOTPSettingsRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_connection.my_connection", "options.0.otp_settings.#", "0"),
				),
			},
		},
	})
}
