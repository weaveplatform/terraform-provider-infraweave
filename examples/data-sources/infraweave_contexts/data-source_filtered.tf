data "infraweave_contexts" "filtered" {

  labels {
    any_of = ["environment:production", "team:platform"]
  }
}

output "contexts_filtered" {
  value = { for item in data.infraweave_contexts.filtered.contexts : item.context_id => item.name }
}
