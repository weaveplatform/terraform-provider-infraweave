data "infraweave_mounted_file" "module" {
  relative_path = "config/settings.json"
  module_id     = "terraform-aws-network"
}

output "mounted_file_module_checksum" {
  value = data.infraweave_mounted_file.module.checksum
}
