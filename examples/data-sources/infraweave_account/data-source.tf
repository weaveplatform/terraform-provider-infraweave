data "infraweave_account" "example" {
}

output "account_details" {
  value = {
    name           = data.infraweave_account.example.name
    tier           = data.infraweave_account.example.tier
    aws_account_id = data.infraweave_account.example.aws_account_id
  }
}
