resource "infraweave_role" "stack_creator" {
  name        = "create-staging-stacks"
  description = "View the staging space and create stacks in it"
  actions     = ["SPACE_READ", "STACK_CREATE"]
}

resource "infraweave_role_attachment" "deployments" {
  role_id    = infraweave_role.stack_creator.id
  space_id   = "staging"
  api_key_id = "deployment-bot"
}
