list "infraweave_stack_gcp_service_account" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "stack-gcp-service-account-production"
  }
}
