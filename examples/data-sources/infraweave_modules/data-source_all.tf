data "infraweave_modules" "all" {
}

output "modules_all" {
  value = { for item in data.infraweave_modules.all.modules : item.module_id => item.name }
}
