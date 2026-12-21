resource "infraweave_api_key" "oidc" {
  name        = "deployment-bot"
  description = "Managed by the platform team"

  oidc {
    client_id          = "infraweave"
    issuer             = "https://token.actions.githubusercontent.com"
    subject_expression = "repo:engineering/infrastructure:ref:refs/heads/main"
    claim_mappings     = { repository = "repository" }
  }
}
