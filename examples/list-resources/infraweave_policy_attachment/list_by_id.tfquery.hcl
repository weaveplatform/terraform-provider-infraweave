list "infraweave_policy_attachment" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    stack_id = "payments"
    id       = "policy-attachment-production"
  }
}
