list "infraweave_role_attachment" "by_user_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    user_id = "operator"
  }
}
