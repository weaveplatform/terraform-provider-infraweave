resource "infraweave_api_key" "example" {
  name        = "deployment-bot"
  description = "Managed by the platform team"
  idp_groups  = ["platform-engineers"]
}
