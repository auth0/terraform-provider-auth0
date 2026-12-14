package organizationtemplate_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

// Templates cannot be deleted, so raise the revision when a recording fails after it created templates.
// Resources of the same kind depend on each other, because the recorder matches requests by method and
// URL only, so parallel creates would get each other's recorded response.
const assignmentRevision = "r3"

// The revision of the template of the test with several organizations.
const assignmentMultipleRevision = "r4"

const testAccAssignmentBase = `
resource "auth0_organization_template" "first" {
	name                                = "Acceptance Test {{.testName}} ` + assignmentRevision + ` First"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}

resource "auth0_organization_template" "second" {
	name                                = "Acceptance Test {{.testName}} ` + assignmentRevision + ` Second"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
	depends_on                          = [auth0_organization_template.first]
}

resource "auth0_organization" "acme" {
	name         = "test-{{.testName | toLower}}"
	display_name = "Acme Inc. {{.testName}}"
}
`

const testAccAssignmentFirst = testAccAssignmentBase + `
resource "auth0_organization_template_assignment" "test" {
	organization_id = auth0_organization.acme.id
	template_id     = auth0_organization_template.first.id
}

data "auth0_organization_template" "by_organization" {
	organization_id = auth0_organization.acme.id
	depends_on      = [auth0_organization_template_assignment.test]
}

data "auth0_organization_template_organizations" "first" {
	template_id = auth0_organization_template.first.id
	depends_on  = [auth0_organization_template_assignment.test]
}
`

const testAccAssignmentSecond = testAccAssignmentBase + `
resource "auth0_organization_template_assignment" "test" {
	organization_id = auth0_organization.acme.id
	template_id     = auth0_organization_template.second.id
}

data "auth0_organization_template" "by_organization" {
	organization_id = auth0_organization.acme.id
	depends_on      = [auth0_organization_template_assignment.test]
}

data "auth0_organization_template_organizations" "first" {
	template_id = auth0_organization_template.first.id
	depends_on  = [auth0_organization_template_assignment.test]
}

data "auth0_organization_template_organizations" "second" {
	template_id = auth0_organization_template.second.id
	depends_on  = [auth0_organization_template_assignment.test]
}
`

// The assignment is removed, and the data source then finds no template for the organization.
const testAccAssignmentRemoved = testAccAssignmentBase + `
data "auth0_organization_template" "by_organization" {
	organization_id = auth0_organization.acme.id
}
`

func TestAccOrganizationTemplateAssignment(t *testing.T) {
	const (
		resourceName       = "auth0_organization_template_assignment.test"
		byOrganizationName = "data.auth0_organization_template.by_organization"
	)

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccAssignmentFirst, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "id", "auth0_organization.acme", "id"),
					resource.TestCheckResourceAttrPair(resourceName, "organization_id", "auth0_organization.acme", "id"),
					resource.TestCheckResourceAttrPair(resourceName, "template_id", "auth0_organization_template.first", "id"),
					resource.TestCheckResourceAttrPair(byOrganizationName, "template_id", "auth0_organization_template.first", "id"),
					resource.TestCheckResourceAttrPair(byOrganizationName, "id", "auth0_organization_template.first", "id"),
					resource.TestCheckResourceAttrPair(byOrganizationName, "name", "auth0_organization_template.first", "name"),
					resource.TestCheckResourceAttr("data.auth0_organization_template_organizations.first", "organization_ids.#", "1"),
					resource.TestCheckResourceAttrPair(
						"data.auth0_organization_template_organizations.first", "organization_ids.0",
						"auth0_organization.acme", "id",
					),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The template changes in place, and the old template no longer lists the organization.
				Config: acctest.ParseTestName(testAccAssignmentSecond, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "id", "auth0_organization.acme", "id"),
					resource.TestCheckResourceAttrPair(resourceName, "template_id", "auth0_organization_template.second", "id"),
					resource.TestCheckResourceAttrPair(byOrganizationName, "template_id", "auth0_organization_template.second", "id"),
					resource.TestCheckResourceAttrPair(byOrganizationName, "name", "auth0_organization_template.second", "name"),
					resource.TestCheckResourceAttr("data.auth0_organization_template_organizations.first", "organization_ids.#", "0"),
					resource.TestCheckResourceAttr("data.auth0_organization_template_organizations.second", "organization_ids.#", "1"),
				),
			},
			{
				// Destroying the assignment keeps the templates.
				Config:      acctest.ParseTestName(testAccAssignmentRemoved, t.Name()),
				ExpectError: regexp.MustCompile(`no organization template is assigned to the organization`),
			},
		},
	})
}

const testAccAssignmentMultiple = `
resource "auth0_organization_template" "shared" {
	name                                = "Acceptance Test {{.testName}} ` + assignmentMultipleRevision + `"
	organization_deletion_behavior      = "allow"
	enforce_permission_ceiling          = false
	enforce_self_assignment_restriction = false
}

resource "auth0_organization" "acme" {
	name         = "test-assign-multi-acme"
	display_name = "Acme Inc. {{.testName}}"
}

resource "auth0_organization" "globex" {
	name         = "test-assign-multi-globex"
	display_name = "Globex Corp. {{.testName}}"
	depends_on   = [auth0_organization.acme]
}

resource "auth0_organization_template_assignment" "acme" {
	organization_id = auth0_organization.acme.id
	template_id     = auth0_organization_template.shared.id
}

resource "auth0_organization_template_assignment" "globex" {
	organization_id = auth0_organization.globex.id
	template_id     = auth0_organization_template.shared.id
}

data "auth0_organization_template_organizations" "shared" {
	template_id = auth0_organization_template.shared.id
	depends_on = [
		auth0_organization_template_assignment.acme,
		auth0_organization_template_assignment.globex,
	]
}
`

func TestAccOrganizationTemplateAssignmentMultiple(t *testing.T) {
	const dataSourceName = "data.auth0_organization_template_organizations.shared"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccAssignmentMultiple, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "id", "auth0_organization_template.shared", "id"),
					resource.TestCheckResourceAttr(dataSourceName, "organization_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "organization_ids.*", "auth0_organization.acme", "id"),
					resource.TestCheckTypeSetElemAttrPair(dataSourceName, "organization_ids.*", "auth0_organization.globex", "id"),
				),
			},
		},
	})
}
