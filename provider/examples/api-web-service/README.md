# API + web service example

This is a small, intentionally unprotected PingAccess configuration for
exercising the provider against the live Admin API. It creates two target
sites, two virtual hosts, an API application/resource, and a Web
application/root resource. The local backends are simple services so the
PingAccess data plane can be tested too, when an engine listener is available.

The API and web application resources are explicitly unprotected and have no
authentication policy. This is for isolated testing only; do not use this
access model in production or expose the demo services to an untrusted network.

## Start the demo backends

From the repository root:

```powershell
docker compose -f provider/examples/api-web-service/docker-compose.yaml up -d --build
curl.exe http://localhost:8081/healthz
curl.exe http://localhost:8081/api/v1/hello
curl.exe -X POST http://localhost:8081/api/v1/echo -H "Content-Type: application/json" -d '{"hello":"world"}'
curl.exe http://localhost:8082/
```

The API listens on port 8081 and the web service on port 8082. These ports are
published on the host. The Terraform sites use `backend_target_host` from the
PingAccess engine's point of view. For PingAccess running in Docker Desktop,
the default `host.docker.internal` normally reaches the host-published ports;
for a native PingAccess installation, set it to `localhost`.

Stop the backends when done:

```powershell
docker compose -f provider/examples/api-web-service/docker-compose.yaml down
```

## Configure and plan

Credentials are read from `PINGACCESS_USERNAME` and `PINGACCESS_PASSWORD`.
The example defaults to the Admin API at `https://localhost:9000`; TLS
verification is disabled by default only for a local development instance.

```powershell
$env:PINGACCESS_USERNAME = "Administrator"
$env:PINGACCESS_PASSWORD = "<your-password>"
$env:TF_CLI_CONFIG_FILE = (Resolve-Path provider/examples/api-web-service/terraform.rc.example).Path
```

`terraform.rc.example` points Terraform to this checkout's development
provider binary. Build it from the repository root, then run a safe default
plan (no managed resources are created unless explicitly enabled):

```powershell
make provider-build
terraform -chdir=provider/examples/api-web-service validate
terraform -chdir=provider/examples/api-web-service plan
```

With a development override, skip `terraform init`; it may try to resolve the
local-only `local/pingaccess` provider from the public registry. The commands
above use the checked-out provider binary directly.

If an engine listener is available, set its origin to have Terraform print
sample end-to-end request commands:

```powershell
make api-web-plan PINGACCESS_ENGINE_ORIGIN=https://localhost:3030
```

To preview the PingAccess resource changes, opt in for planning:

```powershell
terraform -chdir=provider/examples/api-web-service plan -var="enable_mutations=true"
```

Review the plan and confirm names/targets are unique and correct before
applying. Applying creates configuration on the live PingAccess instance;
destroying removes only the resources in this example's Terraform state.

```powershell
terraform -chdir=provider/examples/api-web-service apply -var="enable_mutations=true"
terraform -chdir=provider/examples/api-web-service destroy -var="enable_mutations=true"
```

Use a unique prefix when running multiple copies:

```powershell
terraform -chdir=provider/examples/api-web-service plan -var="application_prefix=pa-demo-team1" -var="enable_mutations=true"
```

## Test requests

The two backend services can be tested directly on ports 8081 and 8082. To
test through PingAccess, an active **engine listener** is also required; the
Admin API on port 9000 is not the request/data-plane listener. Set
`pingaccess_engine_origin` to the engine listener URL (for example, your
configured `https://...` origin). Terraform then prints `pingaccess_test_commands`
with sample API and web requests and the corresponding virtual-host header.

The configured PingAccess paths are:

| Service | Public host | Application path | Example endpoint |
| --- | --- | --- | --- |
| API | `api.example.test` | `/pa-demo-api` | `/pa-demo-api/v1/hello` |
| Web | `web.example.test` | `/pa-demo-web` | `/pa-demo-web/` |

The API backend answers `GET /v1/hello` with JSON and echoes a request body at
`POST /v1/echo`. The web backend serves a small HTML page. Both also expose
`/healthz` for direct backend checks.

Run the end-to-end checks through the PingAccess engine listener with:

```powershell
make api-web-test
```

The test target checks the web response, API hello response, and a JSON echo
request. It defaults to `https://localhost` and skips TLS certificate
verification for this local development instance, like `curl -k`. Override the
origin or application prefix when they differ:

```powershell
make api-web-test API_WEB_TEST_ORIGIN=https://localhost:1443 APPLICATION_PREFIX=pa-demo
```
