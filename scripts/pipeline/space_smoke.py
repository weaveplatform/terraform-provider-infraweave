"""Run Terraform against an isolated loopback Infraweave fixture."""
import json
import os
import subprocess
import tempfile
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

objects = {}
pending = set()
collection = "/api/v1/spaces"
item = collection + "/child"


class Server(BaseHTTPRequestHandler):
    def dispatch(self):
        if self.headers.get("Authorization") != "Bearer fixture":
            return self.send_error(403)
        status = 200
        if self.path.startswith("/api/v1/stacks"):
            stack = "/api/v1/stacks/sample"
            variable = stack + "/configs/TEST"
            if self.path == "/api/v1/stacks" and self.command == "POST":
                request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                body = request["input"]
                assert body["provider"] == "GIT" and body["repositoryURL"] == "https://test.invalid/example.git"
                assert body["space"] == "child"
                body.update(id="sample", managesStateFile=request["manageState"])
                objects[stack] = body
                status = 201
            elif self.path == stack and self.command in ("GET","DELETE"):
                body = dict(objects[stack], config=[objects[variable]] if variable in objects else [])
                if self.command == "DELETE":
                    del objects[stack]
            elif (self.path,self.command) in [(stack+"/configs","POST"),(variable,"PUT")]:
                request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                assert request["writeOnly"] and request["value"] == "fixture-token"
                body = {"id":"TEST","type":"ENVIRONMENT_VARIABLE","writeOnly":True,"checksum":"sample"}
                objects[variable] = body
            elif self.path == stack+"/config-element?id=TEST" and self.command=="GET":
                body = objects[variable]
            elif self.path == variable and self.command=="DELETE":
                body = objects.pop(variable)
            else:
                return self.send_error(404)
        elif self.path.startswith("/api/v1/contexts"):
            key = "/api/v1/contexts/example"
            if self.command in ("POST","PUT"):
                request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                if self.command == "POST":
                    status = 201
                    body = request
                else:
                    body = request["input"]
                body["id"] = "example"
                objects[key] = body
            elif self.path == key and key in objects:
                body = objects[key]
                if self.command == "DELETE":
                    del objects[key]
            elif self.path == "/api/v1/contexts":
                body = {"items":[objects[key]]}
            else:
                return self.send_error(404)
        elif self.path == collection and self.command == "GET":
            body = {"items": [{"id": "tenant"}] + ([objects[item]] if item in objects else [])}
        elif (self.path, self.command) in [(collection, "POST"), (item, "PUT")]:
            body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
            if body.get("parentSpace") != "tenant":
                return self.send_error(400)
            body["id"] = "child"
            objects[item] = body
            pending.add(item)
            status = 201 if self.command == "POST" else 200
        elif self.path == item and self.command == "GET" and item in pending:
            pending.remove(item)
            status = 404
            body = {"type":"urn:infraweave:problem:not-found","status":404,"title":"Not yet visible"}
        elif self.path == item and item in objects:
            body = objects[item]
            if self.command == "DELETE":
                del objects[item]
        else:
            return self.send_error(404)
        self.send_response(status)
        self.send_header("Content-Type", "application/problem+json" if status == 404 else "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(body).encode())

    do_GET = do_POST = do_PUT = do_DELETE = dispatch


with tempfile.TemporaryDirectory() as tmp, HTTPServer(("127.0.0.1", 0), Server) as server:
    threading.Thread(target=server.serve_forever, daemon=True).start()
    path = Path(tmp)
    config = path / "terraform.rc"
    config.write_text('provider_installation {\n dev_overrides {\n "weaveplatform/infraweave" = "' +
                      str(Path("bin").resolve()) + '"\n }\n direct {}\n}\n')
    env = {k: v for k, v in os.environ.items() if k in ("PATH", "HOME", "TMPDIR")}
    log = path / "provider.log"
    env.update(TF_LOG_PROVIDER="DEBUG", TF_LOG_PATH=str(log),
               TF_CLI_CONFIG_FILE=str(config), CHECKPOINT_DISABLE="1",
               INFRAWEAVE_API_KEY_ENDPOINT=f"http://127.0.0.1:{server.server_port}",
               INFRAWEAVE_API_TOKEN="fixture")

    def run(*args):
        subprocess.run(["terraform", *args], cwd=tmp, env=env, check=True)

    tf = path / "main.tf"
    tf.write_text('''terraform {
  required_providers {
    infraweave = { source = "weaveplatform/infraweave" }
  }
}
resource "infraweave_space" "test" {
  name = "first"
  labels = ["test"]
}
resource "infraweave_stack" "test" {
  name = "sample"
  space_id = infraweave_space.test.id
  repository = "example"
  branch = "main"
  raw_git {
    namespace = "local"
    url = "https://test.invalid/example.git"
  }
}
data "infraweave_stack" "test" {
  stack_id = infraweave_stack.test.id
}
resource "infraweave_environment_variable" "test" {
  stack_id = infraweave_stack.test.id
  name = "TEST"
  value_wo = "fixture-token"
  value_wo_version = "first"
}
resource "infraweave_context" "test" {
  name = "first"
  space_id = infraweave_space.test.id
  labels = ["test"]
  before_plan = ["echo test"]
}
data "infraweave_context" "test" {
  context_id = infraweave_context.test.id
}
data "infraweave_contexts" "all" {
  depends_on = [infraweave_context.test]
}
data "infraweave_space" "read" {
  space_id = infraweave_space.test.id
}
''')
    run("apply", "-auto-approve")
    run("plan", "-detailed-exitcode")
    (path / "discover.tfquery.hcl").write_text("""list "infraweave_space" "spaces" {
  provider = infraweave
  include_resource = true
  config { id = "child" }
}
list "infraweave_environment_variable" "variables" {
  provider = infraweave
  include_resource = true
  config { stack_id = "sample" }
}
""")
    query = subprocess.run(["terraform", "query", "-json"], cwd=tmp, env=env,
                           text=True, stdout=subprocess.PIPE)
    if query.returncode or "stack/sample/TEST" not in query.stdout or "child" not in query.stdout:
        raise RuntimeError(query.stdout)
    assert "fixture-token" not in query.stdout
    tf.write_text(tf.read_text().replace("first", "second"))
    run("apply", "-auto-approve")
    if "fixture-token" in (path / "terraform.tfstate").read_text():
        raise RuntimeError("write-only value persisted")
    assert objects[item]["name"] == "second"
    assert objects["/api/v1/contexts/example"]["name"] == "second"
    run("state", "rm", "infraweave_space.test")
    run("import", "infraweave_space.test", "child")
    run("plan", "-detailed-exitcode")
    run("destroy", "-auto-approve")
    events = log.read_text()
    if "fixture-token" in events:
        raise RuntimeError("write-only value logged")
    for event in ("Retrying resource read",
                  "Final JSON to be sent to Infraweave REST API for resource infraweave_space",
                  "Final JSON to be sent to Infraweave REST API for resource infraweave_environment_variable",
                  "Constructing REST request for resource infraweave_space",
                  "Finished constructing REST request for resource infraweave_environment_variable",
                  "Mapping remote state to Terraform state for resource infraweave_stack",
                  "Finished mapping Terraform state for resource infraweave_space",
                  "Finished mapping Terraform state for data source infraweave_space",
                  "Finished mapping Terraform state for data source infraweave_contexts",
                  "Finished Create Method: infraweave_stack",
                  "Finished Read method for data source infraweave_contexts",
                  "Finished updating infraweave_context with ID: example",
                  "Finished ImportState Method: infraweave_space",
                  "Deleting infraweave_environment_variable with ID: stack/sample/TEST"):
        if event not in events:
            raise RuntimeError(f"missing lifecycle event {event}")
    assert not objects
    server.shutdown()
