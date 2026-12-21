resource "infraweave_role_attachment" "flows_project" {
  role_id          = "production-reader"
  space_id         = "root"
  flows_project_id = "release"
}
