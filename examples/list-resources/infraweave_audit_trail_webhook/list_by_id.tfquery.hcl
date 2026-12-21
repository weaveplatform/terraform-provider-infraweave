list "infraweave_audit_trail_webhook" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "audit-trail-webhook-production"
  }
}
