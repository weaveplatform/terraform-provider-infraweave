data "infraweave_ai_integrations" "all" {
}

output "ai_integrations_all_integrations" {
  value = { for item in data.infraweave_ai_integrations.all.integrations : item.integration_id => item.name }
}
