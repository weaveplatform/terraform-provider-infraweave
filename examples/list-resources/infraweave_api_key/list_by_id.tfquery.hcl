list "infraweave_api_key" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "api-key-production"
  }
}
