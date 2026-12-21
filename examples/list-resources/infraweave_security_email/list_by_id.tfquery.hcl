list "infraweave_security_email" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "security-email-production"
  }
}
