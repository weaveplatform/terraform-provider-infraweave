resource "infraweave_template_deployment" "example" {
  name                = "platform-template-deployment"
  space               = "root"
  template_version_id = "example-template-version"
  description         = "Managed by the platform team"

  input {
    id    = "cidr"
    value = "10.20.0.0/16"
  }

  timeouts {
    create = "45m"
    update = "30m"
    delete = "45m"
  }
}
