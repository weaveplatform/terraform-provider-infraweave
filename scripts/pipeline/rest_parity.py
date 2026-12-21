"""Report candidate REST gaps. Operation names alone cannot prove conformance."""
import json
import re
import os
from pathlib import Path

here = Path(__file__).resolve().parent
server = Path(os.getenv("INFRAWEAVE_REPO", here.parents[2] / "infraweave"))
spec = (server / "api/api.openapi.yaml").read_text()
served = set(re.findall(r"^ +operationId: (\w+)", spec, re.M))
if not served:
    raise ValueError("No served operations found")
reference = json.loads((here / "terraform-operations.json").read_text())
schemas = json.loads((here / "terraform-schema.json").read_text())
report = []
for group, entries in schemas.items():
    for key in entries:
        fields = set(reference[group].get(key) or [])
        if key != "spacelift_account":
            fields -= {"id", "name", "type"}
        report.append(dict(group=group, name=key.replace("spacelift_", "infraweave_", 1),
                           matched=sorted(fields & served), unmatched=sorted(fields - served),
                           conformance="UNVERIFIED"))
print(json.dumps(report, indent=2))
