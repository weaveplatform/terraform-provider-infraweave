data "infraweave_ai_integration" "example" {
  integration_id = "production-cloud"
}

output "ai_integration_example_name" {
  value = data.infraweave_ai_integration.example.name
}
