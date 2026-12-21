resource "infraweave_idp_group_mapping" "example" {
  name        = "platform-engineers"
  description = "Managed by the platform team"
}

# Grant different access in production and staging using existing roles.
resource "infraweave_role_attachment" "idp_group_mapping_access" {
  for_each = {
    production = "production-reader"
    staging    = "staging-deployer"
  }

  space_id             = each.key
  role_id              = each.value
  idp_group_mapping_id = infraweave_idp_group_mapping.example.id
}
