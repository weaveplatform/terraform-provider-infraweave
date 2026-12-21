# Attach this context to Terraform workloads that use the CLI runner.
resource "infraweave_context" "example" {
  name           = "production"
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
  description    = "Managed by the platform team"
  labels         = ["environment:production", "team:platform"]
  space_id       = "production"
}
