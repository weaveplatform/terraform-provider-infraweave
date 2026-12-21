resource "infraweave_terraform_provider" "example" {
  space_id    = "root"
  type        = "example"
  description = "Managed by the platform team"
  labels      = ["environment:production", "team:platform"]
  public      = false
}
