resource "infraweave_repo" "example" {
  name        = "infrastructure"
  space_id    = "root"
  description = "Managed by the platform team"
  labels      = ["environment:production", "team:platform"]
  vcs_checks  = "AGGREGATED"
}
