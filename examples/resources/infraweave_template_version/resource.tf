variable "template_yaml" {
  type        = string
  description = "YAML template defining a network stack with a cidr input."
}

resource "infraweave_template_version" "example" {
  state          = "DRAFT"
  template_id    = "example-template"
  version_number = "1.0.0"
  instructions   = "Supply the VPC CIDR and confirm the deployment region."
  template       = var.template_yaml
}
