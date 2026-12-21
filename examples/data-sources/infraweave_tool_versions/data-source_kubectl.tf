data "infraweave_tool_versions" "kubectl" {
  tool = "KUBECTL"
}

output "tool_versions_kubectl_versions" {
  value = data.infraweave_tool_versions.kubectl.versions
}
