provider "auth0" {
  domain        = "<domain>"
  client_id     = "<client-id>"
  client_secret = "<client-secret>"

  # Copy the Management API limits for your plan from
  # https://auth0.com/docs/troubleshoot/customer-support/operational-policies/rate-limit-policy
  # These are the Free plan's.
  rate_limit {
    requests_per_second = 2
    burst               = 2
    max_wait            = "10m"
  }
}
