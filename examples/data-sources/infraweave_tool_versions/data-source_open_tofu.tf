data "infraweave_tool_versions" "open_tofu" {
  tool = "OPEN_TOFU"
}

output "tool_versions_open_tofu_versions" {
  value = data.infraweave_tool_versions.open_tofu.versions
}
