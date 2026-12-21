data "infraweave_template_version" "by_version_number" {
  template_id    = "network"
  version_number = "1.0.0"
}

output "template_version_by_version_number_id" {
  value = data.infraweave_template_version.by_version_number.id
}
