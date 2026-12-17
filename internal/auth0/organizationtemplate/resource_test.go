package organizationtemplate_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const testAccOrganizationTemplateMinimal = `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}}"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}
`

const testAccOrganizationTemplateReferences = `
resource "auth0_connection_profile" "test" {
	name = "Acceptance Test {{.testName}}"
}

resource "auth0_user_attribute_profile" "test" {
	name = "Acceptance Test {{.testName}}"

	user_attributes {
		name             = "email"
		description      = "User's email address"
		label            = "Email"
		profile_required = true
		auth0_mapping    = "email"
	}
}

resource "auth0_client" "test" {
	name = "Acceptance Test {{.testName}}"
}

resource "auth0_role" "test" {
	name = "Acceptance Test {{.testName}}"
}
`

const testAccOrganizationTemplateFull = testAccOrganizationTemplateReferences + `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}}"
	is_default                          = true
	organization_deletion_behavior      = "allow_if_empty"
	connection_deletion_behavior        = "allow_if_empty"
	enforce_permission_ceiling          = true
	enforce_self_assignment_restriction = true
	connection_profile_id               = auth0_connection_profile.test.id
	user_attribute_profile_id           = auth0_user_attribute_profile.test.id
	invitation_landing_client_id        = auth0_client.test.id
	allowed_strategies                  = ["oidc", "samlp"]
	admin_roles_assignment              = [auth0_role.test.id]

	use_for_organization_discovery {
		default_value  = true
		allowed_values = [true, false]
	}

	third_party_client_access {
		default_value  = "block"
		allowed_values = ["allow", "block"]
	}
}
`

const testAccOrganizationTemplateUpdate = testAccOrganizationTemplateReferences + `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}} Updated"
	is_default                          = true
	organization_deletion_behavior      = "allow"
	connection_deletion_behavior        = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = true
	connection_profile_id               = auth0_connection_profile.test.id
	user_attribute_profile_id           = auth0_user_attribute_profile.test.id
	invitation_landing_client_id        = auth0_client.test.id
	allowed_strategies                  = ["waad"]
	admin_roles_assignment              = [auth0_role.test.id]

	use_for_organization_discovery {
		default_value  = false
		allowed_values = [false]
	}

	third_party_client_access {
		default_value  = "block"
		allowed_values = ["block"]
	}
}
`

// The arguments that are not set are removed from the template, so the referenced objects can be deleted.
const testAccOrganizationTemplateRemoved = testAccOrganizationTemplateReferences + `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}} Updated"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = true

	use_for_organization_discovery {
		default_value  = false
		allowed_values = [false]
	}

	third_party_client_access {
		default_value  = "block"
		allowed_values = ["block"]
	}
}
`

const testAccOrganizationTemplateEmptyDiscoveryValues = testAccOrganizationTemplateReferences + `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}} Updated"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = true

	use_for_organization_discovery {
		default_value  = false
		allowed_values = []
	}
}
`

func TestAccOrganizationTemplate(t *testing.T) {
	const resourceName = "auth0_organization_template.test"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccOrganizationTemplateMinimal, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "name", fmt.Sprintf("Acceptance Test %s", t.Name())),
					resource.TestCheckResourceAttr(resourceName, "is_default", "false"),
					resource.TestCheckResourceAttr(resourceName, "organization_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr(resourceName, "connection_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr(resourceName, "enforce_permission_ceiling", "false"),
					resource.TestCheckResourceAttr(resourceName, "enforce_self_assignment_restriction", "false"),
					resource.TestCheckResourceAttr(resourceName, "connection_profile_id", ""),
					resource.TestCheckResourceAttr(resourceName, "user_attribute_profile_id", ""),
					resource.TestCheckResourceAttr(resourceName, "invitation_landing_client_id", ""),
					resource.TestCheckResourceAttr(resourceName, "allowed_strategies.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "admin_roles_assignment.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.default_value", "false"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.allowed_values.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "use_for_organization_discovery.0.allowed_values.*", "false"),
					resource.TestCheckResourceAttr(resourceName, "third_party_client_access.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "third_party_client_access.0.default_value", "block"),
					resource.TestCheckTypeSetElemAttr(resourceName, "third_party_client_access.0.allowed_values.*", "block"),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
					resource.TestCheckResourceAttrSet(resourceName, "updated_at"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: acctest.ParseTestName(testAccOrganizationTemplateFull, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "is_default", "true"),
					resource.TestCheckResourceAttr(resourceName, "organization_deletion_behavior", "allow_if_empty"),
					resource.TestCheckResourceAttr(resourceName, "connection_deletion_behavior", "allow_if_empty"),
					resource.TestCheckResourceAttr(resourceName, "enforce_permission_ceiling", "true"),
					resource.TestCheckResourceAttr(resourceName, "enforce_self_assignment_restriction", "true"),
					resource.TestCheckResourceAttrPair(resourceName, "connection_profile_id", "auth0_connection_profile.test", "id"),
					resource.TestCheckResourceAttrPair(resourceName, "user_attribute_profile_id", "auth0_user_attribute_profile.test", "id"),
					resource.TestCheckResourceAttrPair(resourceName, "invitation_landing_client_id", "auth0_client.test", "id"),
					resource.TestCheckResourceAttr(resourceName, "allowed_strategies.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "allowed_strategies.*", "oidc"),
					resource.TestCheckTypeSetElemAttr(resourceName, "allowed_strategies.*", "samlp"),
					resource.TestCheckResourceAttr(resourceName, "admin_roles_assignment.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "admin_roles_assignment.*", "auth0_role.test", "id"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.default_value", "true"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.allowed_values.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "third_party_client_access.0.default_value", "block"),
					resource.TestCheckResourceAttr(resourceName, "third_party_client_access.0.allowed_values.#", "2"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: acctest.ParseTestName(testAccOrganizationTemplateUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", fmt.Sprintf("Acceptance Test %s Updated", t.Name())),
					resource.TestCheckResourceAttr(resourceName, "is_default", "true"),
					resource.TestCheckResourceAttr(resourceName, "organization_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr(resourceName, "connection_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr(resourceName, "enforce_permission_ceiling", "false"),
					resource.TestCheckResourceAttr(resourceName, "enforce_self_assignment_restriction", "true"),
					resource.TestCheckResourceAttr(resourceName, "allowed_strategies.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "allowed_strategies.*", "waad"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.default_value", "false"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.allowed_values.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "third_party_client_access.0.allowed_values.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "third_party_client_access.0.allowed_values.*", "block"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccOrganizationTemplateRemoved, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "is_default", "false"),
					resource.TestCheckResourceAttr(resourceName, "connection_profile_id", ""),
					resource.TestCheckResourceAttr(resourceName, "user_attribute_profile_id", ""),
					resource.TestCheckResourceAttr(resourceName, "invitation_landing_client_id", ""),
					resource.TestCheckResourceAttr(resourceName, "allowed_strategies.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "admin_roles_assignment.#", "0"),
					// Computed arguments keep the remote value when they are not set.
					resource.TestCheckResourceAttr(resourceName, "connection_deletion_behavior", "allow"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The API accepts an empty list of discovery values.
				Config: acctest.ParseTestName(testAccOrganizationTemplateEmptyDiscoveryValues, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.default_value", "false"),
					resource.TestCheckResourceAttr(resourceName, "use_for_organization_discovery.0.allowed_values.#", "0"),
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

const testAccOrganizationTemplateInvalidName = `
resource "auth0_organization_template" "test" {
	name                                = ""
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}
`

const testAccOrganizationTemplateInvalidBehavior = `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}}"
	organization_deletion_behavior      = "block"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}
`

const testAccOrganizationTemplateEmptyThirdPartyValues = `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}}"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false

	third_party_client_access {
		default_value  = "block"
		allowed_values = []
	}
}
`

func TestAccOrganizationTemplateValidation(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccOrganizationTemplateInvalidName, t.Name()),
				ExpectError: regexp.MustCompile(`expected length of name to be in the range`),
			},
			{
				Config:      acctest.ParseTestName(testAccOrganizationTemplateInvalidBehavior, t.Name()),
				ExpectError: regexp.MustCompile(`expected organization_deletion_behavior to be one of`),
			},
			{
				Config:      acctest.ParseTestName(testAccOrganizationTemplateEmptyThirdPartyValues, t.Name()),
				ExpectError: regexp.MustCompile(`requires 1 item minimum`),
			},
		},
	})
}

const testAccOrganizationTemplateEmptyReference = `
resource "auth0_organization_template" "test" {
	name                                = "Acceptance Test {{.testName}}"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
	connection_profile_id               = ""
}
`

// An empty reference is sent as it is, and the API rejects it.
func TestAccOrganizationTemplateEmptyReference(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccOrganizationTemplateEmptyReference, t.Name()),
				ExpectError: regexp.MustCompile(`format connection-profile-id`),
			},
		},
	})
}

const testAccOrganizationTemplateDuplicateName = `
resource "auth0_organization_template" "first" {
	name                                = "Acceptance Test {{.testName}}"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}

resource "auth0_organization_template" "second" {
	depends_on = [auth0_organization_template.first]

	name                                = "Acceptance Test {{.testName}}"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}
`

// The API rejects a name that another template uses, and the provider returns the error as it is.
func TestAccOrganizationTemplateDuplicateName(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config:      acctest.ParseTestName(testAccOrganizationTemplateDuplicateName, t.Name()),
				ExpectError: regexp.MustCompile(`An organization template with this name already exists`),
			},
		},
	})
}

const testAccDataSourceOrganizationTemplate = testAccOrganizationTemplateMinimal + `
data "auth0_organization_template" "test" {
	template_id = auth0_organization_template.test.id
}
`

func TestAccDataSourceOrganizationTemplate(t *testing.T) {
	const dataSourceName = "data.auth0_organization_template.test"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccDataSourceOrganizationTemplate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "id", "auth0_organization_template.test", "id"),
					resource.TestCheckResourceAttr(dataSourceName, "name", fmt.Sprintf("Acceptance Test %s", t.Name())),
					resource.TestCheckResourceAttr(dataSourceName, "is_default", "false"),
					resource.TestCheckResourceAttr(dataSourceName, "organization_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr(dataSourceName, "connection_deletion_behavior", "allow"),
					resource.TestCheckResourceAttr(dataSourceName, "enforce_permission_ceiling", "false"),
					resource.TestCheckResourceAttr(dataSourceName, "enforce_self_assignment_restriction", "false"),
					resource.TestCheckResourceAttr(dataSourceName, "allowed_strategies.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "admin_roles_assignment.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "use_for_organization_discovery.0.default_value", "false"),
					resource.TestCheckResourceAttr(dataSourceName, "third_party_client_access.0.default_value", "block"),
					resource.TestCheckResourceAttrSet(dataSourceName, "created_at"),
					resource.TestCheckResourceAttrSet(dataSourceName, "updated_at"),
				),
			},
		},
	})
}
