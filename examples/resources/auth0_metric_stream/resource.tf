# Creates a metric stream that sends to Datadog.
resource "auth0_metric_stream" "my_metric_stream_datadog" {
  name = "my-datadog"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "datadog"

    datadog_configuration {
      site    = "datadoghq.com"
      api_key = var.datadog_api_key
    }
  }
}

# Creates a metric stream that sends to an OTLP endpoint.
# The key is write-only, so it is not stored in the Terraform state.
# To use a new key, change `api_key_wo_version`.
resource "auth0_metric_stream" "my_metric_stream_otlp" {
  name   = "my-otlp"
  status = "disabled"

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
      api_key_wo         = var.otlp_api_key
      api_key_wo_version = 1
    }
  }
}

# Creates a metric stream that sends to CloudWatch.
resource "auth0_metric_stream" "my_metric_stream_cloudwatch" {
  name = "my-cloudwatch"

  subscriptions {
    metric_type = "auth0.api_request.count"
  }

  destination {
    type = "cloudwatch"

    cloudwatch_configuration {
      region  = "us-east-1"
      api_key = var.cloudwatch_api_key
    }
  }
}
