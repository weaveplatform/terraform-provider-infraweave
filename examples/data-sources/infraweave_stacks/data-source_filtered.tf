data "infraweave_stacks" "filtered" {
  administrative {
    equals = false
  }

  branch {
    any_of = ["main", "release"]
  }

  commit {
    any_of = ["846bfc49a8b1b8b42d7ed514c91a830e371bf103"]
  }

  labels {
    any_of = ["environment:production", "team:platform"]
  }

  locked {
    equals = false
  }

  name {
    any_of = ["payments-production", "network"]
  }

  project_root {
    any_of = ["services/payments", "modules/network"]
  }

  repository {
    any_of = ["infrastructure", "terraform-aws-network"]
  }

  state {
    any_of = ["FINISHED"]
  }

  vendor {
    any_of = ["TERRAFORM"]
  }

  worker_pool {
    any_of = ["production-runners"]
  }
}

output "stacks_filtered" {
  value = { for item in data.infraweave_stacks.filtered.stacks : item.stack_id => item.name }
}
