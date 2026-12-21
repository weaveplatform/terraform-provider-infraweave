data "infraweave_role" "by_role_id" {
  role_id = "production-reader"
}

output "role_by_role_id_actions" {
  value = data.infraweave_role.by_role_id.actions
}
