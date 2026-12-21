resource "infraweave_role" "example" {
  actions     = ["SPACE_READ", "STACK_CREATE"]
  name        = "production-deployer"
  description = "Managed by the platform team"
}
