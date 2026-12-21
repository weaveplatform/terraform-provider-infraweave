data "infraweave_scheduled_task" "example" {
  scheduled_task_id = "payments/weekday"
}

output "scheduled_task_example_command" {
  value = data.infraweave_scheduled_task.example.command
}
