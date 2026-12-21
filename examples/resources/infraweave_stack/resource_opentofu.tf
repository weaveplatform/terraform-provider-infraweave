resource "infraweave_stack" "opentofu" {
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

  opentofu {
    enable_cpu_profiling   = false
    external_state_access  = false
    use_smart_sanitization = true
    version                = "1.9.0"
    workflow_tool          = "OPENTOFU"
    workspace              = "production"

    logging {
      concise = true
    }
  }
}
