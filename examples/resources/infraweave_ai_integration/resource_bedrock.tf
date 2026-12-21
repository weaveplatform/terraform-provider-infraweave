resource "infraweave_ai_integration" "bedrock" {
  name        = "platform-bedrock"
  description = "Managed by the platform team"
  enabled     = true
  labels      = ["environment:production", "team:platform"]
  space_id    = "production"

  bedrock {
    region         = "us-east-1"
    integration_id = "production-aws"
    profiles       = ["us.amazon.nova-pro-v1:0"]
  }
}
