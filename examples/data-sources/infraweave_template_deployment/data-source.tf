data "infraweave_template_deployment" "example" {
  deployment_id = "deployment-production"
  template_id   = "network"
}

output "template_deployment_example_name" {
  value = data.infraweave_template_deployment.example.name
}
