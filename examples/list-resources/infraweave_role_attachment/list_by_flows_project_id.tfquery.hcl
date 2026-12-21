list "infraweave_role_attachment" "by_flows_project_id" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    flows_project_id = "release"
  }
}
