package metricstream_test

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

// The destination of the recorded tests is a New Relic OTLP endpoint. The API checks the key on create,
// so a recording needs a real New Relic ingest license key in METRIC_NR_LICENSE_KEY.
// A replay does not call the API, so it uses a placeholder.
func apiKey() string {
	if key := os.Getenv("METRIC_NR_LICENSE_KEY"); key != "" {
		return key
	}

	return "test-api-key"
}

func parse(config, testName string) string {
	return acctest.ParseParametersInTemplate(config, map[string]interface{}{
		"testName": testName,
		"apiKey":   apiKey(),
	})
}

const testMetricStreamOtlpCreate = `
resource "auth0_metric_stream" "my_metric_stream" {
  name = "{{.testName}}-otlp"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "otlp"

    otlp_configuration {
      endpoint         = "https://otlp.nr-data.net"
      auth_type        = "api_key"
      auth_header_name = "api-key"
      provider         = "new_relic"
      api_key          = "{{.apiKey}}"
    }
  }
}
`

const testMetricStreamOtlpUpdate = `
resource "auth0_metric_stream" "my_metric_stream" {
  name   = "{{.testName}}-otlp-updated"
  status = "disabled"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "otlp"

    otlp_configuration {
      endpoint         = "https://otlp.nr-data.net"
      auth_type        = "api_key"
      auth_header_name = "api-key"
      provider         = "new_relic"
      api_key          = "{{.apiKey}}"
    }
  }
}
`

const testMetricStreamOtlpReplace = `
resource "auth0_metric_stream" "my_metric_stream" {
  name   = "{{.testName}}-otlp-updated"
  status = "disabled"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "otlp"

    otlp_configuration {
      endpoint         = "https://otlp.nr-data.net"
      auth_type        = "api_key"
      auth_header_name = "api-key"
      provider         = "custom"
      api_key          = "{{.apiKey}}"
    }
  }
}
`

func TestAccMetricStream(t *testing.T) {
	const resourceName = "auth0_metric_stream.my_metric_stream"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: parse(testMetricStreamOtlpCreate, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", fmt.Sprintf("%s-otlp", t.Name())),
					resource.TestMatchResourceAttr(resourceName, "id", regexp.MustCompile(`^est_`)),
					resource.TestCheckResourceAttr(resourceName, "status", "enabled"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.type", "otlp"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.endpoint", "https://otlp.nr-data.net"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.protocol", "http"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.auth_type", "api_key"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.auth_header_name", "api-key"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.provider", "new_relic"),
					resource.TestCheckResourceAttr(resourceName, "subscriptions.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "subscriptions.*", map[string]string{
						"metric_type": "auth0.api_request.count",
					}),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
					resource.TestCheckResourceAttrSet(resourceName, "updated_at"),
				),
			},
			{
				// Name and status change in place.
				Config: parse(testMetricStreamOtlpUpdate, t.Name()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", fmt.Sprintf("%s-otlp-updated", t.Name())),
					resource.TestCheckResourceAttr(resourceName, "status", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.provider", "new_relic"),
				),
			},
			{
				// A destination change replaces the stream.
				Config: parse(testMetricStreamOtlpReplace, t.Name()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "status", "disabled"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.provider", "custom"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"destination.0.otlp_configuration.0.api_key"},
			},
		},
	})
}

const testMetricStreamOtlpWriteOnlyV1 = `
resource "auth0_metric_stream" "my_metric_stream" {
  name = "{{.testName}}-otlp-wo"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "otlp"

    otlp_configuration {
      endpoint           = "https://otlp.nr-data.net"
      auth_type          = "api_key"
      auth_header_name   = "api-key"
      provider           = "new_relic"
      api_key_wo         = "{{.apiKey}}"
      api_key_wo_version = 1
    }
  }
}
`

const testMetricStreamOtlpWriteOnlyV2 = `
resource "auth0_metric_stream" "my_metric_stream" {
  name = "{{.testName}}-otlp-wo"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "otlp"

    otlp_configuration {
      endpoint           = "https://otlp.nr-data.net"
      auth_type          = "api_key"
      auth_header_name   = "api-key"
      provider           = "new_relic"
      api_key_wo         = "{{.apiKey}}"
      api_key_wo_version = 2
    }
  }
}
`

func TestAccMetricStreamWriteOnlyAPIKey(t *testing.T) {
	const resourceName = "auth0_metric_stream.my_metric_stream"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: parse(testMetricStreamOtlpWriteOnlyV1, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", fmt.Sprintf("%s-otlp-wo", t.Name())),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.api_key_wo_version", "1"),
					resource.TestCheckNoResourceAttr(resourceName, "destination.0.otlp_configuration.0.api_key_wo"),
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.api_key", ""),
				),
			},
			{
				// A new key version replaces the stream.
				Config: parse(testMetricStreamOtlpWriteOnlyV2, t.Name()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "destination.0.otlp_configuration.0.api_key_wo_version", "2"),
					resource.TestCheckNoResourceAttr(resourceName, "destination.0.otlp_configuration.0.api_key_wo"),
				),
			},
		},
	})
}
