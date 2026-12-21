resource "infraweave_default_runner_image" "example" {
  public  = "public.ecr.aws/example/runner:1.4.0"
  private = "registry.example.com/platform/runner:1.4.0"
}
