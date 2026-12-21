data "infraweave_space_by_path" "platform" {
  space_path = "Engineering/Platform"
}

resource "infraweave_space" "sandbox" {
  name             = "Sandbox"
  description      = "Isolated integration tests for the platform team"
  parent_space_id  = data.infraweave_space_by_path.platform.id
  inherit_entities = false
  labels           = ["environment:sandbox", "team:platform"]
}
