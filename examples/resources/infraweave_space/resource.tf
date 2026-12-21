resource "infraweave_space" "example" {
  name             = "production"
  description      = "Production workloads owned by the platform team"
  inherit_entities = true
  labels           = ["environment:production", "team:platform"]
  parent_space_id  = "root"
}
