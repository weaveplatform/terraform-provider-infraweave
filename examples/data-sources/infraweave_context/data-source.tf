data "infraweave_context" "example" {
  context_id = "production"
}

output "context_example_name" {
  value = data.infraweave_context.example.name
}
