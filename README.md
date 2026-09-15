# PingAccess Terraform provider and API emulator

This project is pivoting from emulating an archived provider to maintaining a
PingAccess 9.1 Terraform provider. The supplied `api.json` is the API contract.
The emulator remains in the repository as a deterministic acceptance-test
backend and can still exercise the archived
[`iwarapter/pingaccess`](https://registry.terraform.io/providers/iwarapter/pingaccess/latest/docs)
provider.

The new provider is in [`provider/`](provider/README.md), with a generated
[Terraform schema reference](provider/SCHEMA.md). Use `make provider-docs` to
regenerate it and `make provider-docs-check` to check for stale documentation.
It supports the
implemented PingAccess collections, singleton settings, nested application
resources, and JSON compatibility attributes for installation-specific
workflows using Terraform Plugin Framework. It has passed complete apply,
no-change plan, and destroy cycles against this emulator.

The emulator is intentionally stateful and permissive. It stores JSON request
bodies in memory, assigns PingAccess-style IDs, and returns the stored body on
read and update. This makes it suitable for Terraform module development and
tests without a licensed PingAccess installation.

## Run it

With Go 1.22 or newer:

```shell
go run ./cmd/pingaccess-emulator
```

Or with Docker Compose:

```shell
docker compose up --build
```

The server listens on `http://localhost:9000` and exposes the Admin API at
`/pa-admin-api/v3`. Authentication is permissive by default, so the provider's
default `Administrator` / `2Access` credentials work.

The provider fixture under `provider/examples/core` now defaults to a real
PingAccess instance at `https://localhost:9000`; use
`-var='pingaccess_base_url=http://localhost:19000'` when targeting an emulator
running on the alternate acceptance-test port.

For the PingAccess + PingFederate integration, use the Compose-managed stack.
Set the DevOps credentials and start both products on one private Docker
network:

```powershell
$env:PING_IDENTITY_DEVOPS_USER = "<your-devops-user>"
$env:PING_IDENTITY_DEVOPS_KEY = "<your-devops-key>"
make pingaccess-stack-up
```

The Compose stack uses the `getting-started/pingaccess` and
`getting-started/pingfederate` profiles, publishes PingAccess Admin/Engine on
host ports `9000`/`443` and PingFederate Admin/Runtime on `9999`/`9031`, and
provides the `pf-demo.example.test` network alias for PingFederate Runtime.
Inside Docker, PingAccess reaches the PingFederate Admin API at
`https://pingfederate:9999` and Runtime at
`https://pf-demo.example.test:9031`; the Make Terraform targets pass those
addresses into the integration example. For browser redirects, add
`127.0.0.1 pf-demo.example.test` to the Windows hosts file.
The start targets wait for the product containers' Docker health checks (up to
15 minutes by default); override `PING_STACK_STARTUP_TIMEOUT` if first startup
needs longer.

To also start the example API and web backends, use `make pingaccess-demo-up`.
Use `make pingaccess-stack-down` to stop PingAccess and PingFederate while
keeping their containers, or `make pingaccess-demo-down` to stop the identity
stack and remove the demo backend containers. The individual
`pingaccess-start`/`pingfederate-start` and `*-stop` targets manage one service.

The Make targets create Compose-managed containers with project-scoped names.
If old standalone `pingaccess` or `pingfederate` containers are running, stop
them first to release ports `9000`, `443`, `9999`, and `9031` (stopping does
not remove them):

```powershell
docker stop pingaccess pingfederate
```

The Make targets do not remove those existing containers. The API emulator
also uses host port 9000, so stop it before starting the PingAccess container.
Compose does not adopt standalone containers; the Compose-managed products are
fresh instances. If your current PingAccess/PingFederate configuration or
Terraform state must be preserved, back up the state and keep the old
containers intact before switching.

To configure a local PingFederate HTML Form login and protect the demo web
application through PingAccess, see
[`provider/examples/pingfederate-pingaccess`](provider/examples/pingfederate-pingaccess/README.md).
That example uses the official PingFederate Terraform provider alongside this
repository's local PingAccess provider. The quickstart below runs that example
against live PingAccess and PingFederate containers; it does not configure the
API emulator.

### PingAccess + PingFederate Terraform quickstart

The combined example provisions a PingFederate username/password validator and
HTML Form login, OAuth/OIDC clients and token settings, then configures
PingAccess to use PingFederate and protect the demo web application. It makes
real changes to both products. In particular, PingAccess's PingFederate
integration is singleton configuration, so inspect the plan before applying
against any instance that contains settings you need to keep.

Requirements and product-specific details are in the
[example guide](provider/examples/pingfederate-pingaccess/README.md). In brief,
you need Terraform, Docker, the PingAccess provider built from this checkout,
and PingFederate 12.2–13.1 with the OAuth Authorization Server and OpenID
Connect roles enabled. The PingFederate Runtime HTTPS listener (port `9031`)
must be reachable from PingAccess and from the browser. The default browser
hostname `pf-demo.example.test` must resolve to `127.0.0.1` (for example, add
it to the Windows hosts file).

Set the Ping Identity DevOps credentials used to start the containers, then
start PingAccess, PingFederate, and the example backend services:

```powershell
$env:PING_IDENTITY_DEVOPS_USER = "<your-devops-user>"
$env:PING_IDENTITY_DEVOPS_KEY = "<your-devops-key>"
make pingaccess-demo-up
```

Wait for both Admin APIs and the PingAccess Engine to finish starting. Provide
the two products' admin credentials in the current PowerShell session, then
initialize, validate, and inspect the Terraform plan:

```powershell
$env:TF_VAR_pingaccess_username = "<PingAccess admin>"
$env:TF_VAR_pingaccess_password = "<PingAccess admin password>"
$env:TF_VAR_pingfederate_admin_username = "<PingFederate admin>"
$env:TF_VAR_pingfederate_admin_password = "<PingFederate admin password>"

make pf-pa-init
make pf-pa-validate
make pf-pa-plan
```

The `pf-pa-*` Make targets select the example's Terraform CLI configuration,
which installs the official PingFederate provider and uses the local PingAccess
provider built from this checkout. If running Terraform directly instead of
using Make, set `TF_CLI_CONFIG_FILE` to
`provider/examples/pingfederate-pingaccess/terraform.rc.example` first. Review
the plan carefully; the Make plan/apply/destroy targets enable mutations.

After approving the plan, apply it and test the unauthenticated redirect:

```powershell
make pf-pa-apply
curl.exe -k --resolve pf-demo.example.test:443:127.0.0.1 `
  "https://pf-demo.example.test/pa-fed-demo-secure/"
```

Open `https://pf-demo.example.test/pa-fed-demo-secure/` in a browser to complete
the HTML Form sign-in. The demo username is `pa-demo-user`; its password
defaults to `2FederateM0re` and can be overridden with
`TF_VAR_test_user_password`. The OAuth client secrets also default to that
demo-only value; use unique secret values outside a disposable local setup.
Terraform state contains credentials and secret values, so keep it private and
out of version control.

The stock containers use self-signed certificates issued to `localhost`. To
create a Windows-trusted local CA and a SAN certificate for the demo hostnames,
run `make browser-cert-install`. It installs only the CA public certificate in
the current user's Trusted Root store and writes the leaf PFX/PEM under
`.terraform-dev/browser-cert`. The leaf certificate must then be configured on
the PingAccess and PingFederate HTTPS listeners; the target does not replace
listener key pairs automatically. Remove the local CA with
`make browser-cert-uninstall` when finished.

Remove the example resources with:

```powershell
make pf-pa-destroy
```

Destroying the example resets its PingAccess singleton PingFederate settings;
it does not restore any configuration that was present before the apply. Save
the original settings and plan a rollback before using this on a shared
instance.

For a focused live-service check, use [`provider/examples/live-smoke`](provider/examples/live-smoke/README.md).
It runs descriptor, key-pair, engine, replica, export, JWKS, and workflow
reads by default, with separate opt-in lifecycle resources for smoke testing.
From the repository root, `make smoke-plan` runs the read-only check;
`make smoke-mutate` and `make smoke-destroy` manage the opt-in mutation
lifecycle. Set `PINGACCESS_USERNAME` and `PINGACCESS_PASSWORD` in the
environment before invoking those targets.

## What is emulated

- Provider bootstrap: `/version` and the rule, identity mapping, availability
  profile, access-token-validator, and site-authenticator descriptor catalogs.
- Collection CRUD and list filtering for the provider's applications, sites,
  virtual hosts, rules, rule sets, certificates, keypairs, listeners, and other
  managed collection resources.
- Nested application resources at
  `/applications/{applicationId}/resources/{resourceId}`.
- Singleton settings such as auth-token management, OAuth authorization server,
  PingFederate settings, and HTTP request host source.
- Special keypair generate/import/CSR/certificate and trusted-certificate export
  calls used by the corresponding Terraform resources and data sources.
- The five fixed HTTPS listeners expected by `pingaccess_https_listener`.

Common plugin classes from the provider examples are pre-seeded in descriptor
responses. Descriptor field validation is deliberately permissive, allowing the
emulator to round-trip arbitrary configuration JSON.

## Inspect and reset

These emulator-only endpoints are outside the PingAccess context:

```text
GET  /healthz
GET  /__emulator/requests
GET  /__emulator/state
POST /__emulator/reset
```

`/__emulator/requests` is useful for discovering exactly what a Terraform module
sent. Basic Auth values are never stored in the request log.

## Configuration

Flags have equivalent environment variables:

| Flag | Environment variable | Default |
| --- | --- | --- |
| `-addr` | `PINGACCESS_EMULATOR_ADDR` | `:9000` |
| `-context` | `PINGACCESS_CONTEXT` | `/pa-admin-api/v3` |
| `-version` | `PINGACCESS_EMULATOR_VERSION` | `9.1.0.1` |
| `-username` | `PINGACCESS_EMULATOR_USERNAME` | unset |
| `-password` | `PINGACCESS_EMULATOR_PASSWORD` | unset |
| `-seed` | `PINGACCESS_EMULATOR_SEED` | unset |

Basic Auth is enforced only when both username and password are configured.

Use a seed file to add data-source fixtures or plugin classes that are not in
the built-in example catalog. Paths are relative to the PingAccess context:

```json
{
  "collections": {
    "/certificates": [
      {"id": 501, "alias": "test-ca", "status": "VALID"}
    ]
  },
  "descriptors": {
    "/rules/descriptors": [
      {
        "className": "example.CustomRule",
        "configurationFields": [],
        "label": "Custom rule",
        "type": "example.CustomRule"
      }
    ]
  }
}
```

Start it with `-seed seed.json`. Descriptor entries in a seed replace the
built-in catalog for that descriptor path.

## Deliberate limitations

This is an API behavior emulator, not PingAccess itself. State is lost when the
process stops. It does not proxy traffic, validate object relationships, issue
real keys or certificates, or reproduce every PingAccess validation error.

The emulator remains permissive and continues to return `201` for create and
`204` for delete, while PingAccess 9.1's Swagger contract documents `200`.
The new provider deliberately accepts every 2xx response so both systems can
be used for testing.

Run the test suite with:

```shell
go test ./...
```
