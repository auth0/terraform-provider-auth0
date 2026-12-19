package metricstream_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/auth0/terraform-provider-auth0/internal/acctest"
)

const testDataSourceMetricStream = `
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

data "auth0_metric_stream" "my_metric_stream" {
  id = auth0_metric_stream.my_metric_stream.id
}
`

func TestAccDataSourceMetricStream(t *testing.T) {
	const dataSourceName = "data.auth0_metric_stream.my_metric_stream"

	acctest.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				Config: parse(testDataSourceMetricStream, t.Name()),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "id", "auth0_metric_stream.my_metric_stream", "id"),
					resource.TestCheckResourceAttr(dataSourceName, "name", fmt.Sprintf("%s-otlp", t.Name())),
					resource.TestCheckResourceAttr(dataSourceName, "status", "enabled"),
					resource.TestCheckResourceAttr(dataSourceName, "destination.0.type", "otlp"),
					resource.TestCheckResourceAttr(dataSourceName, "destination.0.otlp_configuration.0.endpoint", "https://otlp.nr-data.net"),
					resource.TestCheckResourceAttr(dataSourceName, "destination.0.otlp_configuration.0.protocol", "http"),
					resource.TestCheckResourceAttr(dataSourceName, "destination.0.otlp_configuration.0.provider", "new_relic"),
					resource.TestCheckNoResourceAttr(dataSourceName, "destination.0.otlp_configuration.0.api_key"),
					resource.TestCheckResourceAttr(dataSourceName, "subscriptions.#", "1"),
					resource.TestCheckResourceAttrSet(dataSourceName, "created_at"),
				),
			},
		},
	})
}
