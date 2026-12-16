package role_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const (
	systemRoleID          = "rol_sys_org_super_admin"
	systemRoleName        = "Organization Super Admin"
	systemRoleDescription = "Auth0-managed role granting all My Organization API permissions."
)

// testAccSystemRoleResourceServer is the My Organization API. Creating it creates the System Role.
// The System Role stays in the tenant when the resource server is deleted, and it cannot be deleted.
func testAccSystemRoleResourceServer() string {
	return fmt.Sprintf(`
resource "auth0_resource_server" "my_org" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://%s/my-org/"
}
`, os.Getenv("AUTH0_DOMAIN"))
}

const testAccSystemRoleDataSources = `
data "auth0_role" "by_id" {
	depends_on = [ auth0_resource_server.my_org ]

	role_id = "` + systemRoleID + `"
}

data "auth0_role" "by_name" {
	depends_on = [ auth0_resource_server.my_org ]

	name     = "` + systemRoleName + `"
	type     = "organization"
	owner_id = "auth0"
}
`

const testAccSystemRoleImported = `
resource "auth0_role" "system" {
	name        = "` + systemRoleName + `"
	description = "` + systemRoleDescription + `"
}
`

const testAccSystemRoleImportedDescriptionChanged = `
resource "auth0_role" "system" {
	name        = "` + systemRoleName + `"
	description = "A different description"
}
`

// TestAccSystemRole covers reading the System Role with the data source, importing it into auth0_role,
// the 403 of the API when it is changed, and the destroy that only removes it from the state.
func TestAccSystemRole(t *testing.T) {
	notEmpty := regexp.MustCompile(`^[1-9][0-9]*$`)

	dataSourceChecks := func(dataSourceName string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(dataSourceName, "id", systemRoleID),
			resource.TestCheckResourceAttr(dataSourceName, "name", systemRoleName),
			resource.TestCheckResourceAttr(dataSourceName, "description", systemRoleDescription),
			resource.TestCheckResourceAttr(dataSourceName, "type", "organization"),
			resource.TestCheckResourceAttr(dataSourceName, "owner_id", "auth0"),
			resource.TestMatchResourceAttr(dataSourceName, "permissions.#", notEmpty),
		)
	}

	withResourceServer := func(config string) string {
		return acctest.ParseTestName(testAccSystemRoleResourceServer()+testAccSystemRoleDataSources+config, t.Name())
	}

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: withResourceServer(""),
				Check: resource.ComposeTestCheckFunc(
					dataSourceChecks("data.auth0_role.by_id"),
					dataSourceChecks("data.auth0_role.by_name"),
				),
			},
			{
				Config:             withResourceServer(testAccSystemRoleImported),
				ResourceName:       "auth0_role.system",
				ImportState:        true,
				ImportStateId:      systemRoleID,
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					for _, state := range states {
						if state.ID != systemRoleID {
							continue
						}

						if state.Attributes["type"] != "organization" || state.Attributes["owner_id"] != "auth0" {
							return fmt.Errorf("unexpected type %q and owner_id %q", state.Attributes["type"], state.Attributes["owner_id"])
						}

						return nil
					}

					return fmt.Errorf("the System Role was not imported, got %d states", len(states))
				},
			},
			{
				// The config copies name and description, so the import leaves no diff.
				Config:   withResourceServer(testAccSystemRoleImported),
				PlanOnly: true,
			},
			{
				// The API does not accept changes to a System Role.
				Config:      withResourceServer(testAccSystemRoleImportedDescriptionChanged),
				ExpectError: regexp.MustCompile(`(?i)cannot be modified or deleted`),
			},
			{
				// Removing the resource only removes it from the state, so the data source still finds the role.
				Config: withResourceServer(""),
				Check: resource.ComposeTestCheckFunc(
					dataSourceChecks("data.auth0_role.by_id"),
					dataSourceChecks("data.auth0_role.by_name"),
				),
			},
		},
	})
}
