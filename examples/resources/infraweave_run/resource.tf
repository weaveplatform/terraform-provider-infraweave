resource "infraweave_run" "example" {
  stack_id   = "payments"
  commit_sha = "846bfc49a8b1b8b42d7ed514c91a830e371bf103"
  keepers    = { release = "2026.12.1" }
  proposed   = true

  runtime_config {
    project_root   = "services/payments"
    runner_image   = "registry.example.com/platform/runner:1.4.0"
    after_apply    = ["terraform state list"]
    after_destroy  = ["terraform state list"]
    after_init     = ["terraform validate"]
    after_perform  = ["date -u"]
    after_plan     = ["terraform version"]
    after_run      = ["date -u"]
    before_apply   = ["terraform providers"]
    before_destroy = ["terraform state list"]
    before_init    = ["terraform fmt -check"]
    before_perform = ["pwd"]
    before_plan    = ["terraform workspace show"]

    environment {
      key   = "TF_VAR_region"
      value = "eu-west-1"
    }
  }

  wait {
    continue_on_state   = ["finished"]
    continue_on_timeout = false
    disabled            = false
  }

  timeouts {
    create = "45m"
  }
}
