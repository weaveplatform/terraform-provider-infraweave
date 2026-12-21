data "infraweave_mounted_file" "context" {
  relative_path = "config/settings.json"
  context_id    = "production"
}

output "mounted_file_context_checksum" {
  value = data.infraweave_mounted_file.context.checksum
}
