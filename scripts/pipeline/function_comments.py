"""Generate Go documentation from the same operation bindings as the handlers."""
import json
from pathlib import Path

REVISION = "4afb6844b4c9"
BASE = f"https://github.com/weaveplatform/infraweave/blob/{REVISION}/api/"
INDEX = Path(__file__).with_name("operation_references.json")
OVERRIDES = {"stack_dependency_reference": "stacks",
             "aws_integration_attachment_external_id": "awsIntegrationExternalIdForStack"}
SPECS = {"served": "api.openapi.yaml", "reference": "reference/spacelift/spacelift.openapi.yaml"}


def refresh_index():
    """Refresh the offline documentation links from the sibling Infraweave checkout."""
    import subprocess

    ids = set(json.loads(INDEX.with_name("operations.json").read_text()))
    ids.update(OVERRIDES.values())
    result = {}
    for source, spec in SPECS.items():
        text = subprocess.check_output(
            ["git", "-C", INDEX.resolve().parents[3] / "infraweave", "show", f"{REVISION}:api/{spec}"],
            text=True,
        )
        for number, line in enumerate(text.splitlines(), 1):
            if line.startswith("      operationId: "):
                key = line.split()[-1]
                if key in ids and key not in result:
                    result[key] = [source, number]
    if ids - result.keys():
        raise ValueError(f"Unresolved operations: {ids - result.keys()}")
    INDEX.write_text(json.dumps(result, sort_keys=True, indent=2) + "\n")


if __name__ == "__main__":
    refresh_index()

REFERENCES = json.loads(INDEX.read_text())

READ_PATHS = {
    "account": ["/id", "/name", "/installation-aws-account-id", "/tier"],
    "default_runner_image": ["/default-private-worker-pool-runner-image", "/default-public-worker-pool-runner-image"],
    "stack_dependency_reference": ["/stacks"],
    "tool_versions": ["/terraform-versions", "/open-tofu-versions", "/kubectl-versions", "/terragrunt-versions"],
    "ips": ["/outgoing-ip-addresses", "/outgoing-ipv6-cidrs"],
}

SPECIAL = {
    ("account", "Read"): "Combine account identity, installation AWS account ID and tier.",
    ("role_actions", "Read"): "List enabled actions from the action catalogue.",
    ("aws_integration_attachment_external_id", "Read"): "Resolve the external ID for the target and requested access.",
    ("azure_integration_consent", "Create"): "Confirm admin consent for the Azure integration.",
    ("azure_integration_consent", "Delete"): "Clear the Azure integration consent record.",
    ("stack_destructor", "Delete"): "Destroy the stack's managed infrastructure unless deactivated, then wait for removal.",
    ("stack_dependency_reference", "Read"): "Find the input reference in the owning stack's dependency graph.",
    ("space_by_path", "Read"): "Resolve the space by walking parent links in the visible space hierarchy.",
    ("stack_outputs", "Read"): "Read output metadata from the stack.",
    ("worker_pool_recycle", "Create"): "Cycle the workers in the specified pool.",
    ("task", "Create"): "Start the task and apply the configured run wait policy.",
    ("run", "Create"): "Trigger the run and apply the configured wait policy.",
    ("security_email", "Delete"): "Clear the account security email.",
    ("default_runner_image", "Delete"): "Clear the public and private worker pool image overrides.",
    ("repo_file", "Delete"): "Commit the removal of the file from its repository.",
}


def routes(name, action, method, path):
    """Include alternate paths selected at runtime by the shared REST client."""
    if action == "Read":
        if name == "version":
            return ["GET /modules/{moduleId}/version?id={id}"]
        if name == "template_version":
            return ["GET /templates/{templateId}/template-version?id={id}", "GET /templates/{templateId} (lookup by version number)"]
        if name in READ_PATHS:
            return ["GET " + p for p in READ_PATHS[name]]
        if name in ("role", "user", "idp_group_mapping", "gitlab_integration",
                    "github_enterprise_integration", "bitbucket_cloud_integration",
                    "bitbucket_datacenter_integration", "azure_devops_integration"):
            return ["GET " + path, "GET " + path.split("/{")[0] + " (collection lookup)"]
        if name in ("aws_integration", "azure_integration"):
            return ["GET " + path, "GET /" + name.replace("_", "-") + "-by-name?name={name}"]
        if name == "aws_integration_attachment_external_id":
            path += "/external-id-for-stack?stackId={stackId}&read={read}&write={write}"
        if name in ("environment_variable", "mounted_file", "scheduled_run",
                    "scheduled_task", "scheduled_delete_stack", "policy_attachment"):
            path += "?id={id}"
        if name == "repo_file":
            path += "?path={path}"
    if name == "stack_destructor" and action == "Delete":
        return ["POST " + path + "/runs/discard-all (when requested)",
                "DELETE " + path + "?destroyResources=true", "GET " + path + " (poll until removed)"]
    if name == "role_attachment":
        path = path.replace("user-role-bindings", "{subject}-role-bindings").replace("userRoleBindingId", "bindingId")
    calls = [method + " " + path]
    if path.startswith("/stacks/{stackId}") and name in (
            "environment_variable", "mounted_file", "webhook", "context_attachment",
            "policy_attachment", "aws_integration_attachment", "azure_integration_attachment",
            "aws_role", "stack_aws_role", "gcp_service_account", "stack_gcp_service_account"):
        calls.append(method + " " + path.replace("/stacks/{stackId}", "/modules/{moduleId}"))
        if name in ("environment_variable", "mounted_file"):
            calls.append(method + " " + path.replace("/stacks/{stackId}", "/contexts/{contextId}"))
    if name == "stack_activator" and action in ("Create", "Update"):
        calls.append("POST /stacks/{stackId}/disable")
    if name == "worker_pool" and action == "Update":
        calls.append("POST /worker-pools/{workerPoolId}/reset (when the CSR changes)")
    if name in ("task", "run") and action == "Create":
        calls.append("GET /runs/{runId} (when waiting)")
    return calls


def lifecycle(name, kind, action, binding, operations):
    subject = f"infraweave_{name} {kind}"
    summary = f"// {action} handles the {action} operation for the {subject}."
    if binding == "-":
        text = "Forget the Terraform instance without deleting a remote object."
        if name == "stack_destructor":
            text = "Record the destruction settings for use during Delete."
        elif action == "Update":
            text = "Replace the resource when its configuration changes."
        return f"{summary}\n//\n// Operation: {text}\n// API Calls: None.\n"

    method, path = operations[binding][:2]
    noun = name.replace("_", " ")
    text = {
        "Create": f"Create the {noun} and record its Terraform ID.",
        "Read": ("Resolve the configured lookup and populate the data source."
                 if kind == "data source" else "Refresh Terraform state and remove the instance if it no longer exists."),
        "Update": f"Update the {noun} using its existing ID.",
        "Delete": f"Remove the {noun} identified by Terraform state.",
    }[action]
    if action == "Read" and name in ("contexts","spaces","modules","stacks","repos","policies","worker_pools","saved_filters","vcs_agent_pools","ai_integrations","aws_integrations","azure_integrations"):
        text = f"Collect matching {noun} across all visible pages."
    if name == "stack_activator" and action in ("Create", "Update"):
        text = "Enable or disable the target stack."
    text = SPECIAL.get((name, action), text)
    lines = [summary, "//", "// Operation: " + text, "// API Calls:"]
    for call in routes(name, action, method, path):
        verb, route = call.split(" ", 1)
        lines.append(f"//   - {verb} /api/v1{route}")
    key = OVERRIDES.get(name, binding) if action == "Read" else binding
    source, number = REFERENCES[key]
    reference = source == "reference"
    spec = f"{SPECS[source]}#L{number}"
    lines.extend(["//", "// Reference: " + BASE + spec])
    if reference:
        lines.append("// Note: The primary operation is present only in the reference contract at this revision.")
    return "\n".join(lines) + "\n"
