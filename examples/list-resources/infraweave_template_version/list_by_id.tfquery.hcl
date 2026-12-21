list "infraweave_template_version" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    template_id = "network"
    id          = "template-version-production"
  }
}
