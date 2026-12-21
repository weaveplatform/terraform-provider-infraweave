resource "infraweave_repo_file" "example" {
  content        = jsonencode({ log_level = "info", region = "eu-west-1" })
  path           = "config.json"
  repo_id        = "infrastructure"
  author_email   = "automation@example.com"
  author_name    = "Deployment Bot"
  commit_message = "Configure production logging"
  encrypt        = false
  file_mode      = "0644"
}
