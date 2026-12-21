data "infraweave_template_version" "by_version_id" {
  template_id = "network"
  version_id  = "01JDE8Z7WJ70X2CNSW37Y8FPRE"
}

output "template_version_by_version_id_id" {
  value = data.infraweave_template_version.by_version_id.id
}
