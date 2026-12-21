data "infraweave_modules" "filtered" {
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

  name {
    any_of = ["payments-production", "network"]
  }

  project_root {
    any_of = ["services/payments", "modules/network"]
  }

  repository {
    any_of = ["infrastructure", "terraform-aws-network"]
  }

  worker_pool {
    any_of = ["production-runners"]
  }
}

output "modules_filtered" {
  value = { for item in data.infraweave_modules.filtered.modules : item.module_id => item.name }
}
