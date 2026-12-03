package workloadidentityissuer_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const testAccWorkloadIdentityIssuerCreate = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	issuer   = "https://issuer.example.com/{{.testName}}"
	jwks_uri = "https://auth0.auth0.com/.well-known/jwks.json"
}
`

const testAccWorkloadIdentityIssuerUpdate = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	display_name = "Acceptance Test - {{.testName}}"
	issuer       = "https://issuer.example.com/{{.testName}}/v2"
	jwks_uri     = "https://auth0.auth0.com/.well-known/jwks.json"

	mappings {
		source_claim = "sub"
		target_claim = "subject"
	}

	mappings {
		source_claim = "repository"
		target_claim = "repo"
	}
}
`

const testAccWorkloadIdentityIssuerRemoveDisplayName = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	issuer   = "https://issuer.example.com/{{.testName}}/v2"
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
`

const testAccWorkloadIdentityIssuerWithoutSubjectMapping = `
resource "auth0_workload_identity_issuer" "my_issuer" {
	issuer   = "https://issuer.example.com/{{.testName}}/v2"
	jwks_uri = "https://auth0.auth0.com/.well-known/jwks.json"

	mappings {
		source_claim = "repository"
		target_claim = "repo"
	}
}
`

func TestAccWorkloadIdentityIssuer(t *testing.T) {
	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: acctest.ParseTestName(testAccWorkloadIdentityIssuerCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "issuer", "https://issuer.example.com/"+t.Name()),
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "jwks_uri", "https://auth0.auth0.com/.well-known/jwks.json"),
					// Auth0 adds the default mapping when no mappings are set.
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "mappings.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_workload_identity_issuer.my_issuer", "mappings.*", map[string]string{
						"source_claim": "sub",
						"target_claim": "subject",
					}),
					resource.TestCheckResourceAttrSet("auth0_workload_identity_issuer.my_issuer", "created_at"),
				),
			},
			{
				Config: acctest.ParseTestName(testAccWorkloadIdentityIssuerUpdate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "display_name", "Acceptance Test - "+t.Name()),
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "issuer", "https://issuer.example.com/"+t.Name()+"/v2"),
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "mappings.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("auth0_workload_identity_issuer.my_issuer", "mappings.*", map[string]string{
						"source_claim": "repository",
						"target_claim": "repo",
					}),
				),
			},
			{
				ResourceName:      "auth0_workload_identity_issuer.my_issuer",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: acctest.ParseTestName(testAccWorkloadIdentityIssuerRemoveDisplayName, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "display_name", ""),
					resource.TestCheckResourceAttr("auth0_workload_identity_issuer.my_issuer", "mappings.#", "2"),
				),
			},
			{
				Config:      acctest.ParseTestName(testAccWorkloadIdentityIssuerWithoutSubjectMapping, t.Name()),
				ExpectError: regexp.MustCompile("`target_claim` set to \"subject\""),
			},
		},
	})
}
