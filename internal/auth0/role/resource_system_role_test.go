package role_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const (
	systemRoleID          = "rol_sys_org_super_admin"
	systemRoleName        = "Organization Super Admin"
	systemRoleDescription = "Auth0-managed role granting all My Organization API permissions."
)

// testAccSystemRoleResourceServer is the My Organization API. Creating it creates the System Role.
// The System Role stays in the tenant when the resource server is deleted.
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

// TestAccSystemRole covers reading the System Role with the data source, and the rejection of its import
// into auth0_role.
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
				// The role is read with the data source, so the resource rejects the import.
				Config:        withResourceServer(testAccSystemRoleImported),
				ResourceName:  "auth0_role.system",
				ImportState:   true,
				ImportStateId: systemRoleID,
				ExpectError:   regexp.MustCompile(`is a System Role and cannot be imported`),
			},
		},
	})
}
