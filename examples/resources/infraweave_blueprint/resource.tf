variable "blueprint_yaml" {
  type        = string
  description = "YAML template defining a network stack with a cidr input."
}

resource "infraweave_blueprint" "example" {
  name        = "platform-blueprint"
  space       = "root"
  state       = "DRAFT"
  description = "Managed by the platform team"
  labels      = ["environment:production", "team:platform"]
  template    = var.blueprint_yaml
}
