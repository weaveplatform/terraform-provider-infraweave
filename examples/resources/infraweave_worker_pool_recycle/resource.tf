resource "infraweave_worker_pool_recycle" "example" {
  worker_pool_id = "production-runners"
  keepers        = { release = "2026.12.1" }
}
