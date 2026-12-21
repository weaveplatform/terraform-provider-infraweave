list "infraweave_vcs_agent_pool" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-vcs-agent-pool"
  }
}
