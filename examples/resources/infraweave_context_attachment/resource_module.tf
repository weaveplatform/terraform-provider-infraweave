resource "infraweave_context_attachment" "module" {
  context_id = "production"
  priority   = 10
  module_id  = "terraform-aws-network"
}
