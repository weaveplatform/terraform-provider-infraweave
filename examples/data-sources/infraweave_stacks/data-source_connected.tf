data "infraweave_stacks" "release" {
  labels {
    any_of = ["environment:production"]
  }
  branch {
    any_of = ["main", "release"]
  }
}

resource "infraweave_policy_attachment" "release_review" {
  for_each  = toset([for stack in data.infraweave_stacks.release.stacks : stack.stack_id])
  stack_id  = each.key
  policy_id = "review-deletions"
}
