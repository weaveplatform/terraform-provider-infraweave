data "infraweave_gitlab_webhook_endpoint" "example" {
}

output "gitlab_webhook_endpoint_example_webhook_endpoint" {
  value = data.infraweave_gitlab_webhook_endpoint.example.webhook_endpoint
}
