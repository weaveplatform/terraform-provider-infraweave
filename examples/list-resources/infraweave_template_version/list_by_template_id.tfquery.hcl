list "infraweave_template_version" "by_template_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    template_id = "network"
  }
}
