data "infraweave_scheduled_run" "example" {
  scheduled_run_id = "payments/weekday"
}

output "scheduled_run_example_name" {
  value = data.infraweave_scheduled_run.example.name
}
