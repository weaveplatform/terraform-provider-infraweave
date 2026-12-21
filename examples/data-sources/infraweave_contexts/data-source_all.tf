data "infraweave_contexts" "all" {
}

output "contexts_all" {
  value = { for item in data.infraweave_contexts.all.contexts : item.context_id => item.name }
}
