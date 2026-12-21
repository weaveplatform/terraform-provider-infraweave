list "infraweave_idp_group_mapping" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-idp-group-mapping"
  }
}
