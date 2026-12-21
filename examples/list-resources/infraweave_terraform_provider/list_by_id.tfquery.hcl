list "infraweave_terraform_provider" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "terraform-provider-production"
  }
}
