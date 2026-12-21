# Import the shared integration before changing its enabled state.
resource "infraweave_ai_integration" "shared" {
  enabled = true
  spacelift {}
}
