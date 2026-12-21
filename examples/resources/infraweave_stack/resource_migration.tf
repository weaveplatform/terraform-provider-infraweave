variable "state_path" {
  type        = string
  description = "Local path to the Terraform state file to migrate."
}

resource "infraweave_stack" "migration" {
  branch                           = "main"
  name                             = "payments-production"
  repository                       = "infrastructure"
  additional_project_globs         = ["modules/network/**", "shared/**"]
  after_apply                      = ["terraform state list"]
  after_destroy                    = ["terraform state list"]
  after_init                       = ["terraform validate"]
  after_perform                    = ["date -u"]
  after_plan                       = ["terraform version"]
  after_run                        = ["date -u"]
  allow_run_promotion              = true
  autodeploy                       = false
  autoretry                        = true
  before_apply                     = ["terraform providers"]
  before_destroy                   = ["terraform state list"]
  before_init                      = ["terraform fmt -check"]
  before_perform                   = ["pwd"]
  before_plan                      = ["terraform workspace show"]
  description                      = "Managed by the platform team"
  enable_local_preview             = true
  enable_sensitive_outputs_upload  = false
  enable_well_known_secret_masking = true
  git_sparse_checkout_paths        = ["services/payments", "modules"]
  labels                           = ["environment:production", "team:platform"]
  manage_state                     = true
  prevent_changes_when_locked      = true
  project_root                     = "services/payments"
  protect_from_deletion            = true
  runner_image                     = "registry.example.com/platform/runner:1.4.0"
  slug                             = "payments-production"
  space_id                         = "production"
  terraform_external_state_access  = false
  terraform_smart_sanitization     = true
  terraform_version                = "1.10.5"
  terraform_workflow_tool          = "TERRAFORM_FOSS"
  terraform_workspace              = "production"
  worker_pool_id                   = "production-runners"
  import_state_file                = var.state_path
}
