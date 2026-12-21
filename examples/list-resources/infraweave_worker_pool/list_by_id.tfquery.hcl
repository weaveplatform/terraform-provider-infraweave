list "infraweave_worker_pool" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "worker-pool-production"
  }
}
