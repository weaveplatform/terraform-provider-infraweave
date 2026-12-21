list "infraweave_vcs_agent_pool" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "vcs-agent-pool-production"
  }
}
