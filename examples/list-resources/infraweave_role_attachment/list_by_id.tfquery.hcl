list "infraweave_role_attachment" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    user_id = "operator"
    id      = "role-attachment-production"
  }
}
