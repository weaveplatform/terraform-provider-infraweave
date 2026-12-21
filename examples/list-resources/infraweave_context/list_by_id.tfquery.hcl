list "infraweave_context" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "context-production"
  }
}
