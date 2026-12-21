data "infraweave_ips" "example" {
}

output "ips_example" {
  value = data.infraweave_ips.example.ips
}
