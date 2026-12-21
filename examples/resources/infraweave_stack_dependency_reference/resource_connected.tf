resource "infraweave_stack_dependency" "payments_network" {
  stack_id            = "payments"
  depends_on_stack_id = "network"
  trigger_always      = false
}

# Re-run payments when the upstream VPC changes.
resource "infraweave_stack_dependency_reference" "payments_vpc" {
  stack_dependency_id = infraweave_stack_dependency.payments_network.id
  output_name         = "vpc_id"
  input_name          = "TF_VAR_vpc_id"
  trigger_always      = false
}
