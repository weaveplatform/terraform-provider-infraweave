list "infraweave_context_attachment" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    context_id = "production"
    id         = "context-attachment-production"
  }
}
