data "infraweave_idp_group_mapping" "example" {
  name = "platform-engineers"
}

output "idp_group_mapping_example_description" {
  value = data.infraweave_idp_group_mapping.example.description
}
