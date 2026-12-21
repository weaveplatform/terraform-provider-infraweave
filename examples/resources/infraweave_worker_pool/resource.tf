variable "worker_csr" {
  type        = string
  description = "Base64-encoded certificate signing request from the worker."
}

resource "infraweave_worker_pool" "example" {
  name                      = "production-runners"
  description               = "Managed by the platform team"
  drift_detection_run_limit = 4
  labels                    = ["environment:production", "team:platform"]
  space_id                  = "production"
  csr                       = var.worker_csr
}
