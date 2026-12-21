resource "infraweave_role_attachment" "idp_group_mapping" {
  role_id              = "production-reader"
  space_id             = "root"
  idp_group_mapping_id = "platform-engineers"
}
