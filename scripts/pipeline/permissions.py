"""Snapshot Infraweave authorization actions alongside the operation bindings."""
import json
from pathlib import Path
import re
import subprocess

from function_comments import REVISION

INDEX = Path(__file__).with_name("operation_permissions.json")


def refresh():
    """Read operation-level actions only from the served OpenAPI specification."""
    spec = subprocess.check_output(
        ["git", "-C", INDEX.resolve().parents[3] / "infraweave", "show",
         f"{REVISION}:api/api.openapi.yaml"], text=True)
    ids = set(json.loads(INDEX.with_name("operations.json").read_text()))
    ids.update(["space", "spaceCreate", "spaceUpdate", "spaceDelete", "moduleVersion", "workerPoolReset"])
    # Secondary requests and alternate parent routes can require different actions.
    alternates = {}
    for path, section in re.findall(r"^  (/[^:\n]+):\n(.*?)(?=^  /|^components:)",spec,re.M|re.S):
        if not re.fullmatch(r"/(?:modules|contexts)/[^/]+/(?:configs|aws-role|gcp-service-account|webhooks-integrations|policies|contexts|aws-integrations|azure-integrations)(?:/[^/]+)?|/[^/]+-role-bindings(?:/[^/]+)?|/stacks/[^/]+/(?:disable|runs/discard-all)|/worker-pools/[^/]+/reset",path):
            continue
        for method,body in re.findall(r"^    (get|post|put|delete):\n(.*?)(?=^    [a-z]+:|\Z)",section,re.M|re.S):
            action=re.search(r"^      x-infraweave-action: ([A-Z0-9_]+)$", body,re.M)
            if action:
                route = re.sub(r"\{[^}]+\}", "*",path)
                alternates[method.upper()+" "+route]=action[1]
    result = {}
    for block in re.split(r"^    (?:get|put|patch|post|delete):$", spec, flags=re.M):
        op = re.search(r"^      operationId: (\w+)$", block, re.M)
        action = re.search(r"^      x-infraweave-action: ([A-Z0-9_]+)$", block, re.M)
        if op and action and op[1] in ids:
            result[op[1]] = action[1]
    if not result:
        raise ValueError("Missing Infraweave operation permissions")
    INDEX.write_text(json.dumps({"operations":result,"alternates":alternates}, indent=2, sort_keys=True)+"\n")


if __name__ == "__main__":
    refresh()
