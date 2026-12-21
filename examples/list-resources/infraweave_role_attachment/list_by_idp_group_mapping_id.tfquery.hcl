list "infraweave_role_attachment" "by_idp_group_mapping_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    idp_group_mapping_id = "platform-engineers"
  }
}
