# A workload identity issuer that Auth0 trusts for Workload Federation.
resource "auth0_workload_identity_issuer" "github_actions" {
  display_name = "GitHub Actions"
  issuer       = "https://token.actions.githubusercontent.com"
  jwks_uri     = "https://token.actions.githubusercontent.com/.well-known/jwks"

  # When you set mappings, one mapping must have target_claim set to "subject".
  mappings {
    source_claim = "sub"
    target_claim = "subject"
  }

  mappings {
    source_claim = "repository"
    target_claim = "repo"
  }
}
