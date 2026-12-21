resource "infraweave_stack" "terragrunt" {
  branch                           = "main"
  name                             = "payments-production"
  repository                       = "infrastructure"
  additional_project_globs         = ["shared/network/**", "shared/**"]
  allow_run_promotion              = true
  autodeploy                       = false
  autoretry                        = true
  description                      = "Managed by the platform team"
  enable_local_preview             = true
  enable_sensitive_outputs_upload  = false
  enable_well_known_secret_masking = true
  git_sparse_checkout_paths        = ["services/payments", "modules"]
  labels                           = ["environment:production", "team:platform"]
  prevent_changes_when_locked      = true
  project_root                     = "services/payments"
  protect_from_deletion            = true
  runner_image                     = "registry.example.com/platform/runner:1.4.0"
  slug                             = "payments-production"
  space_id                         = "production"
  worker_pool_id                   = "production-runners"

  gitlab {
    id        = "engineering"
    namespace = "engineering"
  }

  terragrunt {
    prefix_resource_names_with_module_name = true
    skip_replan                            = false
    terraform_version                      = "1.10.5"
    terragrunt_version                     = "0.72.0"
    tool                                   = "TERRAFORM_FOSS"
    use_run_all                            = true
    use_smart_sanitization                 = true
    use_state_management                   = true
  }
}
