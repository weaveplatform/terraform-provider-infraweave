resource "infraweave_stack" "pulumi" {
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

  pulumi {
    login_url  = "https://api.pulumi.com"
    stack_name = "platform/payments/production"
  }
}
