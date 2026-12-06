# PingAccess in front of an AI Gateway

Configures PingAccess as the front door of one AI Gateway environment ([darkedges/aigateway](https://github.com/darkedges/aigateway)):
a site for the gateway, a virtual host, and three API applications.

| Application | Context root | Protection |
| --- | --- | --- |
| API | `/v1` | `/v1/environments/*` (the console's API) needs an AuthStack token for the environment. `/v1/{environment}/*` (applications calling a gateway) is open at PingAccess, because the gateway checks its own token (`cf-aig-authorization`); set `require_authstack_token_for_applications` to require an AuthStack token as well. |
| Management | `/client/v4` | Open at PingAccess. Terraform's Cloudflare provider sends a management token that is not a JWT, so only the gateway can check it. |
| Console | `/admin` | Open: static files, the console signs in by itself. |

## Try it

```
docker compose -f compose.authstack.yaml up -d --build      # the emulator, on authstack_default, 127.0.0.1:19100
cd provider/examples/aigateway
cp terraform.tfvars.example terraform.tfvars                 # set environment_id
terraform init   # with the provider dev override, as the other examples
terraform apply -var enable_mutations=true
```

Tokens for the validator come from the AuthStack environment: its keys are at `/{environment}/as/jwks`.

## What this does and does not prove

The emulator stores this configuration and answers the admin API; it **does not proxy or enforce anything**. This example has
been applied, re-planned with no changes, updated, imported and destroyed against it. It has **not** been run against a real
PingAccess: the validator's class name and field names come from the `core` example, and the context-root overlap and
resource-matching order (a wildcard under `/v1`) are unchecked. Use `data "pingaccess_descriptors"` on a real instance to confirm.
A real PingAccess needs a licence and its engine listener; point `gateway_target` at the gateway as that engine reaches it.
