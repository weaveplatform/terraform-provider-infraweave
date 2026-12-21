resource "infraweave_drift_detection" "example" {
  schedule     = ["0 6 * * 1-5"]
  stack_id     = "payments"
  ignore_state = false
  reconcile    = false
  timezone     = "Europe/London"
}
