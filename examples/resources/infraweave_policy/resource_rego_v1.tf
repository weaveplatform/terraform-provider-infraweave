resource "infraweave_policy" "rego_v1" {
  body        = <<-REGO
    package spacelift

    deny contains msg if {
      input.plan.resource_changes[_].change.actions[_] == "delete"
      msg := "Deletion requires review"
    }
  REGO
  name        = "review-deletions"
  type        = "PLAN"
  description = "Block plans that delete managed resources"
  engine_type = "REGO_V1"
  labels      = ["environment:production", "team:platform"]
  space_id    = "production"
}
