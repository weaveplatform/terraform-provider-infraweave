data "infraweave_drift_detection" "example" {
  ignore_state = true
  stack_id     = "payments"
}

output "drift_detection_example_id" {
  value = data.infraweave_drift_detection.example.id
}
