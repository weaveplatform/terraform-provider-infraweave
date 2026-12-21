list "infraweave_template_deployment" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-template-deployment"
  }
}
