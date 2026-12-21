list "infraweave_drift_detection" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "drift-detection-production"
  }
}
