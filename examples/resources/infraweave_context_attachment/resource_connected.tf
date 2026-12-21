resource "infraweave_context" "region" {
  name        = "eu-west-1-defaults"
  description = "Regional settings for production workloads"
  space_id    = "production"
  labels      = ["team:platform", "region:eu-west-1"]
}

resource "infraweave_environment_variable" "region" {
  context_id = infraweave_context.region.id
  name       = "AWS_REGION"
  value      = "eu-west-1"
  write_only = false
}

resource "infraweave_context_attachment" "regional" {
  for_each   = toset(["payments", "invoicing"])
  context_id = infraweave_context.region.id
  stack_id   = each.key
  priority   = 10

  depends_on = [infraweave_environment_variable.region]
}
