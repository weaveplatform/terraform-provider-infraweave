resource "infraweave_template" "example" {
  name        = "platform-template"
  space       = "root"
  description = "Managed by the platform team"
  labels      = ["environment:production", "team:platform"]
}
