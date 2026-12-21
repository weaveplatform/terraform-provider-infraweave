data "infraweave_named_webhook" "example" {
  webhook_id = "deployment-events"
}

output "named_webhook_example_name" {
  value = data.infraweave_named_webhook.example.name
}
