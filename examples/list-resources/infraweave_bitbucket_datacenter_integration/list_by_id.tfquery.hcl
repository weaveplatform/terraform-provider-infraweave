list "infraweave_bitbucket_datacenter_integration" "by_id" {
  provider         = infraweave
  limit            = 1
  include_resource = true

  config {
    id = "bitbucket-datacenter-integration-production"
  }
}
