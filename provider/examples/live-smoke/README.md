# Live PingAccess smoke fixture

This fixture is intended for a real PingAccess Admin API, normally
`https://localhost:9000`. It performs read-only checks by default. Mutating
resources are disabled unless `enable_mutations=true` is explicitly supplied.
The default plan also reads environment, HTTP monitoring,
logging, application defaults, token-provider, OIDC, PingFederate, PingOne, and
administrator-authentication metadata, plus application resources and
configuration-import workflow status. It reads the rule descriptor catalog;
set `rule_descriptor_type` to a type from that catalog to read one descriptor
individually. Administrator configuration responses are marked sensitive in
Terraform. Set `pingone_connection_id` to query a particular existing PingOne
connection, or `config_export_workflow_id` to read a completed export workflow's
sensitive JSON payload. `replica_admin_id` enables a sensitive replica
configuration-file read; use an ID listed in the `replica_admin_ids` output.
These ID-specific checks are omitted by default.

The browser-session-only `adminSessionInfo` checks are omitted by default
because they returned HTTP 403 with API Basic authentication during live
verification; opt in with `check_admin_session_endpoints=true` only when testing
a compatible session configuration.

Configure credentials through environment variables:

```powershell
$env:PINGACCESS_USERNAME = "Administrator"
$env:PINGACCESS_PASSWORD = "<your-password>"
```

The provider source is `local/pingaccess`, so Terraform must be told where the
development binary lives. Copy `terraform.rc.example` to `terraform.rc`, adjust
the path if necessary, and set the CLI configuration in PowerShell:

```powershell
Copy-Item terraform.rc.example terraform.rc
$env:TF_CLI_CONFIG_FILE = (Resolve-Path .\terraform.rc).Path
```

With a development override, `terraform init` is not required and can attempt
to query the public registry. Run the fixture directly:

```powershell
terraform plan
terraform apply
```

The replica-admin status check is disabled by default because a primary
PingAccess console returns HTTP 503 for the replica-only endpoint. Enable it
when targeting a replica node:

```powershell
terraform plan -var='check_replica_admin_status=true'
```

For the lifecycle smoke test, opt in deliberately:

```powershell
terraform apply -var='enable_mutations=true'
terraform plan
terraform destroy -var='enable_mutations=true'
```

Review the generated plan before applying to a shared instance. The fixture
creates a shared secret, virtual host, site, rule, application, and agent when
mutations are enabled. Use a unique `test_prefix` for parallel environments.

The fixture pins provider version `0.1.0` to match the rebuilt binary. The
development override is local-only and should not be committed as a global
Terraform configuration.

From the repository root, the included Makefile provides the same workflow:

```powershell
make smoke-plan
make smoke-mutate
make smoke-destroy
```

`make smoke-lifecycle` runs the mutation apply followed by destroy. The Makefile
rebuilds the local provider before each target; credentials remain in
`PINGACCESS_USERNAME` and `PINGACCESS_PASSWORD` environment variables.
Set `CHECK_REPLICA_ADMIN_STATUS=true` when running a replica-node check.
