data "infraweave_worker_pool" "example" {
  worker_pool_id = "production-runners"
}

output "worker_pool_example_name" {
  value = data.infraweave_worker_pool.example.name
}
