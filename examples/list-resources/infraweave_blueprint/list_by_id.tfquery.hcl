list "infraweave_blueprint" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "blueprint-production"
  }
}
