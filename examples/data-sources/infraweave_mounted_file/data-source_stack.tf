data "infraweave_mounted_file" "stack" {
  relative_path = "config/settings.json"
  stack_id      = "payments"
}

output "mounted_file_stack_checksum" {
  value = data.infraweave_mounted_file.stack.checksum
}
