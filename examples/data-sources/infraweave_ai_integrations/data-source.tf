data "infraweave_ai_integrations" "example" {
  ai_provider        = "OpenAI"
  labels             = ["environment:production", "team:platform"]
  spacelift_provided = false
}

output "ai_integrations_example_integrations" {
  value = { for item in data.infraweave_ai_integrations.example.integrations : item.integration_id => item.name }
}
