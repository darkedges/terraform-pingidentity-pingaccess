# PingAccess API coverage snapshot

Source: the checked-in PingAccess 9.1.0.1 `api.json`, audited on 2026-09-14.
It contains 195 path templates and 368 HTTP operations.

## Route-template coverage

The provider currently has Terraform surfaces for 194 of the 195 path
templates. This route count includes explicit endpoint mappings, the standard
ID-addressed child paths for managed collections, and the generic descriptor
catalog and type-specific descriptor data sources. It is a route-family
measure, not an operation or method coverage percentage: a route may have a
read-only data source while its `PUT`, `POST`, or `DELETE` operation remains
unimplemented.

The remaining unmatched path template is:

| Method | Path | Current assessment |
| --- | --- | --- |
| `PUT` | `/users/{id}/password` | Administrator credential rotation. Deliberately excluded until a dedicated sensitive-input resource and lockout-safe lifecycle are designed. |

`POST /adminConfig/replicaAdmins/{id}/config` is exposed as the sensitive
`pingaccess_replica_admin_config` data source. The Swagger file does not declare
its response schema/content type, and the live instance currently reports no
replica-admin IDs, so its response decoding remains unverified against a real
replica.

## Known method-level gaps on mapped paths

Read-only data sources now cover the GET forms of several configuration
surfaces. Their write/reset operations are still intentionally absent:

- `PUT` and `DELETE` on `/adminConfig`.
- `PUT` and `DELETE` on `/auth/basic`, `/auth/oauth`, `/auth/oidc`,
  `/auth/tokenProvider`, and `/auth/webSession`.
- `PUT` on `/authTokenManagement/keySet`.
- `POST` on `/config/import/workflows`.

These operations can alter administrator authentication or apply a
configuration import, so they need resource-specific state and recovery
behavior rather than a generic JSON CRUD wrapper. The operation-by-operation
audit should continue to verify methods on every remaining route family before
claiming full API coverage.

The live smoke fixture covers read-only metadata, descriptor catalog and
single-descriptor reads, and optional reads requiring an existing PingOne
connection or completed export workflow. The default read-only smoke plan passed
against `https://localhost:9000` on 2026-09-14, and a targeted lookup of the live
`cidr` rule descriptor also passed. The replica-admin inventory returned an
empty list, so no live config-file request was attempted. PingAccess returned HTTP 403 for
`adminSessionInfo` and `checkOnly` with API Basic authentication, so those
session-oriented fixture checks are now opt-in. No apply was run. The fixture's
existing local state also refers to shared-secret ID `5`, which PingAccess
reported as already deleted; review/reconcile that state before applying.

The administrator password operation remains intentionally unimplemented.
