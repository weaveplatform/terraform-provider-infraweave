list "infraweave_mounted_file" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "stack/payments/config/settings.json"
  }
}
