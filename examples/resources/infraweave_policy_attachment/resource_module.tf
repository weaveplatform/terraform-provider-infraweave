resource "infraweave_policy_attachment" "module" {
  policy_id = "review-deletions"
  module_id = "terraform-aws-network"
}
