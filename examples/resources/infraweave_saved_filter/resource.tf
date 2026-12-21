resource "infraweave_saved_filter" "example" {
  data      = jsonencode({ labels = ["team:platform"] })
  is_public = false
  name      = "platform-saved-filter"
  type      = "stacks"
}
