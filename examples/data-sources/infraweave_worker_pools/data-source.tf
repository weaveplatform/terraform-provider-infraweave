data "infraweave_worker_pools" "example" {
}

output "worker_pools_example" {
  value = { for item in data.infraweave_worker_pools.example.worker_pools : item.worker_pool_id => item.name }
}
