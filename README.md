# Terraform Provider for Infraweave

Development build of the protocol 6 provider for `weaveplatform/infraweave`.
The provider registers all 57 resources and 62 data sources from the
Spacelift v1.62.0 snapshot. This is a conformance development build.
Use a disposable tenant. Most service mappings still need successful
end-to-end testing, particularly optional inputs, imports, nested vendor
settings, secret rotation and reference-only endpoints.

## Terraform queries

All 57 managed types have a matching list resource under
`internal/services/list-resources/<domain>/v1`. Use Terraform 1.14 or later
and put list blocks in a `.tfquery.hcl` file. Run `terraform query` to discover
identities or `terraform query -generate-config-out=imports.tf` to generate
configuration for review.

```hcl
list "infraweave_space" "spaces" {
  provider = infraweave
  config {
    name = "engineering"
  }
}

list "infraweave_environment_variable" "variables" {
  provider         = infraweave
  include_resource = true
  config {
    stack_id = "sample"
  }
}
```

The optional `id` and `name` filters match an exact Terraform ID and display
name. Scoped queries require one parent identifier from the list schema.
For example, environment variables accept a stack, module or context ID.
Nested identities retain their route parameters so imports can use the same
Read method as ordinary refreshes. Existing string imports remain available.
Setting `include_resource` reads each match and can return sensitive state.

For stack activators, stack destructors and worker pool recycling, queries
identify eligible parent objects. These operations have no independent remote
record of Terraform ownership. Review generated imports carefully, especially
for stack destructors. Reference-only endpoints require server support.

## Lifecycle implementation

Service packages under `internal/services/{resources,datasources}/<domain>/v1`
contain the Framework entry points, schemas and models. Each resource builds its request in `construct.go`. Resources and data sources
map responses in `state.go` with `MapRemoteStateToTerraform`. The lifecycle
methods load Framework models and save the mapped models with `State.Set`.
Shared per-field wrappers in `internal/services/common/convert` preserve
explicit zero values and empty collections. Write-only inputs are retrieved
from configuration during request construction and excluded from state.

Each resource CRUD operation has a three-minute default deadline, including
request construction, REST calls, follow-up reads and polling. Run and task
creation default to one hour. Stack destructor deletion defaults to 30 minutes.
Existing `timeouts` blocks accept positive durations such as `"10m"` for run
and task creation, stack destructor deletion, and template deployment creation,
update and deletion. An earlier Terraform deadline always takes precedence.

After Create and Update, the provider saves the ID, routing keys and any
one-time credentials, then calls the resource's Read method. Only Read maps
remote state. The provider retries transient responses and stale values up to
30 times at two-second intervals, subject to a 90-second deadline or an earlier
caller deadline. A failed post-write refresh preserves the partial state. The log field
`initiating_operation` distinguishes Read, Create and Update. During ordinary
refresh a confirmed missing object removes the instance from state. An
unstructured HTTP 404 reports an error and retains the instance.

Resource CRUD handlers use `internal/services/common/errors/rest` to interpret
HTTP failures. A 403 diagnostic includes the API action when documented.
The action snapshot comes from the served OpenAPI specification pinned in
`scripts/pipeline/function_comments.py`. Run `python3 scripts/pipeline/permissions.py`
with the sibling Infraweave checkout before regenerating after a spec change.
Reference-only operations may have no declared permission.

The space implementations use the generated API client directly. Other services bind their operations in
`crud.go` or `read.go` and delegate transport, request construction, polling
and state conversion to `internal/services/common/crud`. Most requests use
`sdk.Client.Do` with explicit HTTP method and path bindings.

Edit `scripts/pipeline/bindings.txt` to change a service’s bindings. Its
columns are type, read, create, update and delete. A dash identifies a
lifecycle step with no independent remote operation. Data-source-only types
have just the first two columns. The operation snapshot uses Infraweave's
served OpenAPI specification overlaid on the Spacelift REST reference.
Change `scripts/pipeline/mappings.py` for shared mapping generation and run
`make generate` after changing generator inputs. The space lifecycle files
are hand-written and remain untouched by generation.

## Provider logging

Run `TF_LOG_PROVIDER=DEBUG terraform plan` to see operation starts, targets
and completions, including REST request construction and Terraform state
mapping. Successful create and update constructors log a redacted copy of
the final REST JSON at DEBUG when a body exists. Free-form strings and
sensitive payloads are masked. Response bodies are omitted.
Delete targets are logged at INFO. REST failures log the operation and HTTP
status at WARN. CRUD completion messages appear only after success. Treat logs as sensitive because Terraform object
IDs can include stack names, file paths or variable names.

## Local development

- `make build` compiles the local provider into bin/.
- `make smoke` uses Terraform with an isolated local REST fixture and temporary state.
- `make generate` regenerates models and schemas from the pinned Terraform export.
- `go test ./internal/provider` checks protocol registration,
  reads with HTTP 403 across the catalog, denied writes, pagination and selected
  successful lifecycle paths. Denial tests verify dispatch and error propagation
  only. They do not validate the server's acceptance of the payload.
- `make -s rest-parity` prints candidate operation matches against the sibling
  Infraweave checkout. Set INFRAWEAVE_REPO to override its location. The
  operation export misses calls in shared helpers and contains nested fields.
  Matches require review and do not demonstrate live conformance.

Use INFRAWEAVE_API_KEY_ENDPOINT with INFRAWEAVE_API_TOKEN or the pair
INFRAWEAVE_API_KEY_ID and INFRAWEAVE_API_KEY_SECRET. Use HTTPS outside local tests.
Access to the pinned github.com/weaveplatform/infraweave Go module is required.

The snapshots in scripts/pipeline originate from Infraweave's
api/reference/spacelift at 4afb6844b4c9. See NOTICE for attribution.

## Provider releases

Release Please creates the version tag and release notes. A push of a
`vX.Y.Z` tag starts the provider release workflow. To retry a release,
run **Terraform Provider Release** manually with the existing tag.
All release jobs use `ubuntu-latest`.

Configure `GPG_PRIVATE_KEY` and, for an encrypted key,
`GPG_PRIVATE_KEY_PASSPHRASE` in GitHub Actions. Register the corresponding
public key with the Terraform Registry. If the Infraweave module is private,
set `INFRAWEAVE_READ_TOKEN` to a token with read access to that repository.

Run `goreleaser check` to validate the configuration. To build unsigned
archives locally, run `goreleaser release --snapshot --skip=publish,sign`
with an empty `dist/` directory. The release includes ZIPs for Linux,
macOS and Windows on amd64 and arm64. The signed SHA256SUMS file covers
the six archives and the Terraform protocol 6 registry manifest.
