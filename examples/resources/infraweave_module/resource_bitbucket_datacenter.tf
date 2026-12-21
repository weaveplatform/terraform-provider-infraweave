resource "infraweave_module" "bitbucket_datacenter" {
  name                      = "network"
  branch                    = "main"
  repository                = "terraform-aws-network"
  administrative            = false
  description               = "Managed by the platform team"
  enable_local_preview      = true
  git_sparse_checkout_paths = ["modules/network", "shared"]
  labels                    = ["environment:production", "team:platform"]
  project_root              = "modules/network"
  protect_from_deletion     = true
  public                    = false
  runner_image              = "registry.example.com/platform/runner:1.4.0"
  shared_accounts           = ["engineering"]
  space_id                  = "production"
  space_shares              = ["development", "staging"]
  terraform_provider        = "aws"
  worker_pool_id            = "production-runners"
  workflow_tool             = "TERRAFORM_FOSS"

  bitbucket_datacenter {
    id        = "engineering"
    namespace = "engineering"
  }
}
