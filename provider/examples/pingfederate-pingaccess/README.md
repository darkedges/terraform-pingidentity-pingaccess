# PingFederate HTML Form + PingAccess OIDC example

This example configures a one-user PingFederate HTML Form login, backed by the
Simple Username Password Credential Validator (PCV), then uses PingFederate as
the OpenID Connect provider for a protected PingAccess web application. It
reuses the demo web backend on host port `8082` from `api-web-service`.

It manages objects in both products. The `enable_mutations` variable defaults
to `false`; the Make plan/apply/destroy targets explicitly set it to `true`.
The PingAccess PingFederate settings are singleton configuration, so applying
this example changes the active PingAccess token-provider integration. Inspect
the plan before applying, especially on a shared instance.

## Prerequisites

- Terraform 1.4 or newer, Docker, and the checked-out PingAccess provider.
- PingFederate 12.2–13.1 for the pinned provider series. The `edge` image is
  expected to be 13.1; update `pingfederate_product_version` if your image
  reports a different supported version.
- PingFederate's OAuth Authorization Server role and OpenID Connect must be
  enabled. The example requests only the mandatory `openid` scope, so it does
  not require the optional `profile` common scope. The example emits the
  current role status as an output; the PingFederate provider exposes this
  status read-only, so enable roles in PingFederate first if either is false.
- Start both products with `make pingaccess-stack-up`. This Compose stack puts
  PingAccess and PingFederate on the same Docker network, publishes the
  PingFederate Admin and Runtime listeners on `9999` and `9031`, and adds the
  `pf-demo.example.test` DNS alias to the PingFederate container. The runtime
  port must remain `9031` so the OIDC issuer URL is reachable from both Docker
  and the browser.
- The user-facing PingAccess web host (default `pf-demo.example.test`) must
  resolve to the local machine. Add `127.0.0.1 pf-demo.example.test` to the
  Windows hosts file or choose another hostname and configure DNS accordingly.
- The `pf-pa-plan` and `pf-pa-apply` Make targets export the public TLS
  certificates from the live PingFederate Admin and Runtime listeners, import
  them into PingAccess, and create a dedicated trusted certificate group. This
  avoids relying on a built-in group ID or globally trusting arbitrary
  certificates. The generated PEM files are kept under `.terraform-dev/`, which
  is git-ignored. The example still skips hostname verification because the
  stock local certificates are issued to `localhost`; keep this setting
  development-only. When invoking Terraform directly, export the two listener
  certificates first or set `pingfederate_admin_certificate_file` and
  `pingfederate_runtime_certificate_file` to PEM file paths. You may set
  `pingaccess_trusted_certificate_group_id` to an existing trusted group to
  bypass creation of the dedicated group.
- The API + web example's backend must be running:

  ```powershell
  make demo-services-up
  ```

For the complete local stack, run `make pingaccess-demo-up`; this also starts
the API/web backends. If you only need the identity products, run
`make pingaccess-stack-up`. The Make target waits for the product containers'
Docker health checks before returning. If the former standalone containers are
running, stop them first so they release their published ports; the Compose
targets leave old containers untouched. Compose creates fresh instances rather
than adopting standalone containers, so preserve the old containers and back
up Terraform state before switching if you need to retain their current
configuration.

## Initialize and plan

The development CLI config points Terraform at the local PingAccess provider.
The `pf-pa-*` Make targets select it automatically; initialize the external
PingFederate provider with:

```powershell
make provider-build
make pf-pa-init
make pf-pa-validate
```

`pf-pa-init` also places the local PingAccess build into a filesystem mirror;
that lets Terraform initialize the un-published local provider while installing
PingFederate normally from the Terraform Registry. If this repository is in a
different directory, update both local paths in `terraform.rc.example` first.
The Make plan/apply/destroy targets also configure Terraform to contact the
PingFederate Admin API at `localhost:9999`, and to set PingAccess's Admin and
Runtime connection hosts to the Compose DNS names `pingfederate` and
`pf-demo.example.test`. When invoking Terraform directly, set the matching
`pingfederate_admin_host`, `pingfederate_runtime_host`, and provider URL
variables yourself.

Provide the PingAccess and PingFederate admin credentials. For convenience,
the demo HTML Form password and both OAuth client secrets default to
`2FederateM0re`; this shared value is for a disposable local demo only. Override
all three with strong, unique secrets for any other environment. Set credentials
in the current PowerShell session (or use a protected secret manager):

```powershell
$env:TF_VAR_pingaccess_username = "<PingAccess admin>"
$env:TF_VAR_pingaccess_password = "<PingAccess admin password>"
$env:TF_VAR_pingfederate_admin_username = "<PingFederate admin>"
$env:TF_VAR_pingfederate_admin_password = "<PingFederate admin password>"
$env:TF_VAR_test_user_password = "<password for pa-demo-user>"
$env:TF_VAR_resource_server_client_secret = "<unique secret for the PA resource-server client>"
$env:TF_VAR_web_management_client_secret = "<unique secret for the PA web-session client>"
```

Then review the proposed changes:

```powershell
make pf-pa-plan
```

The plan includes the HTML Form IdP adapter and PCV in PingFederate, OAuth/OIDC
clients and token settings, PingAccess's PingFederate admin/runtime/token
settings, a web session, and the protected demo application. Passwords and
client secrets use sensitive Terraform attributes, but Terraform state still
contains secret values; protect local state and never commit it.

## Apply and test

After reviewing the plan, apply it:

```powershell
make pf-pa-apply
```

In a browser, visit `https://pf-demo.example.test/pa-fed-demo-secure/` (replace
the prefix if changed). Configure the browser-trusted certificate described
below first. PingAccess should redirect to PingFederate's HTML Form; sign in with
`pa-demo-user` and the value supplied for `test_user_password`.

The backend also exposes a development diagnostics page, protected via PingAccess, at
`https://pf-demo.example.test/pa-fed-demo-secure/debug`. It displays headers
forwarded by PingAccess and decodes JWT payloads when a JWT is present, while
redacting raw cookies and authorization values. The example attaches a JWT
identity mapping that sends `X-PingAccess-Auth`, a PingAccess-issued JWT containing
the subject and available `id_token`/`access_token` attributes. This is not itself
the original PingFederate ID token. Token claims are redacted in the display;
the reference access token is opaque, and an ID token may not be available.
Decoding a JWT here does not verify its signature.

The directly published backend port bypasses PingAccess protection. Do not
expose this diagnostic endpoint or the backend ports outside a disposable
development environment.

To inspect the unauthenticated redirect from PowerShell:

```powershell
curl.exe -k --resolve pf-demo.example.test:443:127.0.0.1 `
  "https://pf-demo.example.test/pa-fed-demo-secure/"
```

For the complete browser flow, `pf-demo.example.test` must resolve to
`127.0.0.1` on the host as well as to the PingFederate container alias on the
Compose network. This lets PingAccess fetch discovery metadata over Docker DNS
while the browser follows the same OIDC issuer URL through the published
Runtime port.

## Browser-trusted local certificate

The stock containers present self-signed certificates for `localhost`, so Chrome
will reject `pf-demo.example.test` and HSTS prevents bypassing the warning. On
Windows, run:

```powershell
make browser-cert-install
```

This creates a local CA and a SAN certificate for the demo hostnames, then
installs only the CA public certificate into the current user's Windows Trusted
Root store. The generated leaf PFX is written under `.terraform-dev/browser-cert`
with the development-only password `changeit`. The certificate must also be
configured on the PingAccess and PingFederate HTTPS listeners before Chrome can
use it. The `pf-pa-*` Make targets enable this wiring automatically after the
certificate exists: they import the PFX into both products, select it for
PingFederate Admin/Runtime, and select it for PingAccess's fixed `ENGINE`
listener. If you invoke Terraform directly, set `use_browser_certificate=true`
and provide `browser_certificate_pfx_file` and
`browser_certificate_pfx_password`. Remove
the local trust entry when finished:

```powershell
make browser-cert-uninstall
```

## Cleanup

```powershell
make pf-pa-destroy
```

Destroy removes the namespaced PingFederate resources and demo PingAccess app,
but deleting PingAccess's three singleton PingFederate settings resets those
settings rather than restoring a previous configuration. On a shared instance,
save the prior settings and plan the rollback before using destroy.
