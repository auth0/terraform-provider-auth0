package organization_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

// testAccOrganizationMemberSystemRole assigns the System Role, which Auth0 creates together with
// the My Organization API. The resource server makes sure that the role exists.
func testAccOrganizationMemberSystemRole() string {
	return fmt.Sprintf(`
resource "auth0_resource_server" "my_org" {
	name       = "Acceptance Test - {{.testName}}"
	identifier = "https://%s/my-org/"
}

resource "auth0_user" "user" {
	depends_on = [ auth0_resource_server.my_org ]

	connection_name = "Initial-Connection"

	email    = "{{.testName}}@auth0.com"
	password = "Zx9!kQ2#vLm8@Rt5pW"
}

resource "auth0_organization" "org" {
	depends_on = [ auth0_user.user ]

	name         = "some-org-{{.testName}}"
	display_name = "{{.testName}}"
}

resource "auth0_organization_member" "member" {
	depends_on = [ auth0_organization.org ]

	organization_id = auth0_organization.org.id
	user_id         = auth0_user.user.id
}

resource "auth0_organization_member_role" "system_role" {
	depends_on = [ auth0_organization_member.member ]

	organization_id = auth0_organization.org.id
	user_id         = auth0_user.user.id
	role_id         = "rol_sys_org_super_admin"
}
`, os.Getenv("AUTH0_DOMAIN"))
}

func TestAccOrganizationMemberRoleSystem(t *testing.T) {
	testName := strings.ToLower(t.Name())

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccOrganizationMemberSystemRole(), testName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_organization_member_role.system_role", "role_id", "rol_sys_org_super_admin"),
					resource.TestCheckResourceAttr("auth0_organization_member_role.system_role", "role_name", "Organization Super Admin"),
					resource.TestCheckResourceAttrSet("auth0_organization_member_role.system_role", "role_description"),
				),
			},
		},
	})
}
