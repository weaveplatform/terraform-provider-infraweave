resource "infraweave_role_attachment" "example" {
  role_id  = "production-reader"
  space_id = "root"
  user_id  = "operator"
}
