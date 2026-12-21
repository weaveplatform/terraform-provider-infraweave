resource "infraweave_user" "example" {
  username         = "operator"
  invitation_email = "operator@example.com"
}

# Grant different access in production and staging using existing roles.
resource "infraweave_role_attachment" "user_access" {
  for_each = {
    production = "production-reader"
    staging    = "staging-deployer"
  }

  space_id = each.key
  role_id  = each.value
  user_id  = infraweave_user.example.id
}
