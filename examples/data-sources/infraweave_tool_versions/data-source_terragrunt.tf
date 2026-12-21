data "infraweave_tool_versions" "terragrunt" {
  tool = "TERRAGRUNT"
}

output "tool_versions_terragrunt_versions" {
  value = data.infraweave_tool_versions.terragrunt.versions
}
