list "infraweave_worker_pool" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "production-runners"
  }
}
