list "infraweave_worker_pool_recycle" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "worker-pool-recycle-production"
  }
}
