data "infraweave_vcs_agent_pool" "example" {
  vcs_agent_pool_id = "vcs-agent-pool-production"
}

output "vcs_agent_pool_example_name" {
  value = data.infraweave_vcs_agent_pool.example.name
}
