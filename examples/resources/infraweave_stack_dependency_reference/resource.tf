resource "infraweave_stack_dependency_reference" "example" {
  input_name          = "network_id"
  output_name         = "vpc_id"
  stack_dependency_id = "example-stack-dependency"
  trigger_always      = true
}
