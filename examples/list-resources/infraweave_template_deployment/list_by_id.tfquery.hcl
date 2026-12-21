list "infraweave_template_deployment" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "template-deployment-production"
  }
}
