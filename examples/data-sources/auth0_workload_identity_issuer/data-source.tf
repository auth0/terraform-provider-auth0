# Find an issuer by its ID.
data "auth0_workload_identity_issuer" "by_id" {
  issuer_id = "wii_XXXXXXXXXXXXXXXXXXXXXX"
}

# Find an issuer by its issuer URL.
data "auth0_workload_identity_issuer" "by_url" {
  issuer = "https://token.actions.githubusercontent.com"
}
