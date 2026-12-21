list "infraweave_template_version" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    template_id = "network"
    name        = "1.0.0"
  }
}
