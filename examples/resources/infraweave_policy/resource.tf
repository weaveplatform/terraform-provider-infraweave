resource "infraweave_policy" "example" {
  body        = <<-REGO
    package spacelift

    deny[msg] {
      input.plan.resource_changes[_].change.actions[_] == "delete"
      msg := "Deletion requires review"
    }
  REGO
  name        = "review-deletions"
  type        = "PLAN"
  description = "Block plans that delete managed resources"
  engine_type = "REGO_V0"
  labels      = ["environment:production", "team:platform"]
  space_id    = "production"
}
