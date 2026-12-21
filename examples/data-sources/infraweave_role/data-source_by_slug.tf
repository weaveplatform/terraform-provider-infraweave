data "infraweave_role" "by_slug" {
  slug = "production-reader"
}

output "role_by_slug_actions" {
  value = data.infraweave_role.by_slug.actions
}
