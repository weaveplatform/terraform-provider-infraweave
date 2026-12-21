resource "infraweave_scheduled_run" "example" {
  name     = "weekday-plan"
  stack_id = "payments"
  every    = ["0 6 * * 1-5"]
  timezone = "Europe/London"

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
}
