list "infraweave_role_attachment" "by_api_key_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    api_key_id = "deployment-bot"
  }
}
