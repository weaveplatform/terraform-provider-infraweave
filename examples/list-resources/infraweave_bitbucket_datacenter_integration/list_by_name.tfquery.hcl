list "infraweave_bitbucket_datacenter_integration" "by_name" {
  provider         = infraweave
  limit            = 50
  include_resource = false

  config {
    name = "platform-bitbucket-datacenter-integration"
  }
}
