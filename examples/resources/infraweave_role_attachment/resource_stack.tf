resource "infraweave_role_attachment" "stack" {
  role_id  = "production-reader"
  space_id = "root"
  stack_id = "payments"
}
