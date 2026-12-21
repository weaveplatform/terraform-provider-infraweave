list "infraweave_context_attachment" "by_context_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    context_id = "production"
  }
}
