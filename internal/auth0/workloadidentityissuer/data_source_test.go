package workloadidentityissuer_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const testAccWorkloadIdentityIssuerDataSourceByID = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	display_name = "Acceptance Test - {{.testName}}"
	issuer       = "https://issuer.example.com/{{.testName}}"
	jwks_uri     = "https://auth0.auth0.com/.well-known/jwks.json"
}

data "auth0_workload_identity_issuer" "by_id" {
	issuer_id = auth0_workload_identity_issuer.my_issuer.id
}
`

const testAccWorkloadIdentityIssuerDataSourceByURL = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	display_name = "Acceptance Test - {{.testName}}"
	issuer       = "https://issuer.example.com/{{.testName}}"
	jwks_uri     = "https://auth0.auth0.com/.well-known/jwks.json"
}

data "auth0_workload_identity_issuer" "by_url" {
	issuer = auth0_workload_identity_issuer.my_issuer.issuer
}
`

func TestAccDataSourceWorkloadIdentityIssuer(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccWorkloadIdentityIssuerDataSourceByID, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.auth0_workload_identity_issuer.by_id", "id", "auth0_workload_identity_issuer.my_issuer", "id"),
					resource.TestCheckResourceAttr("data.auth0_workload_identity_issuer.by_id", "display_name", "Acceptance Test - "+t.Name()),
					resource.TestCheckResourceAttr("data.auth0_workload_identity_issuer.by_id", "issuer", "https://issuer.example.com/"+t.Name()),
					resource.TestCheckResourceAttr("data.auth0_workload_identity_issuer.by_id", "mappings.#", "1"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccWorkloadIdentityIssuerDataSourceByURL, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.auth0_workload_identity_issuer.by_url", "issuer_id", "auth0_workload_identity_issuer.my_issuer", "id"),
					resource.TestCheckResourceAttr("data.auth0_workload_identity_issuer.by_url", "display_name", "Acceptance Test - "+t.Name()),
				),
			},
		},
	})
}
