resource "infraweave_role_attachment" "api_key" {
  role_id    = "production-reader"
  space_id   = "root"
  api_key_id = "deployment-bot"
}
