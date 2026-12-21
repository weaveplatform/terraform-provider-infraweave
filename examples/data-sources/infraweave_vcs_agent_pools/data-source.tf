data "infraweave_vcs_agent_pools" "example" {
}

output "vcs_agent_pools_example" {
  value = { for item in data.infraweave_vcs_agent_pools.example.vcs_agent_pools : item.vcs_agent_pool_id => item.name }
}
