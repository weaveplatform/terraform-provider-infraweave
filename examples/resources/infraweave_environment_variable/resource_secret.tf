variable "deployment_token" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "infraweave_environment_variable" "secret" {
  name             = "DEPLOYMENT_TOKEN"
  stack_id         = "payments"
  description      = "Managed by the platform team"
  value_wo         = var.deployment_token
  value_wo_version = "1"
}
