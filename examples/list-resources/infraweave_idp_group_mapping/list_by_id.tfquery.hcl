list "infraweave_idp_group_mapping" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "idp-group-mapping-production"
  }
}
