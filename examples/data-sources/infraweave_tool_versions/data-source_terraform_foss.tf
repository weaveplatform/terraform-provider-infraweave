data "infraweave_tool_versions" "terraform_foss" {
  tool = "TERRAFORM_FOSS"
}

output "tool_versions_terraform_foss_versions" {
  value = data.infraweave_tool_versions.terraform_foss.versions
}
