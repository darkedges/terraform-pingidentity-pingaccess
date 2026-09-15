# Terraform live-smoke targets for the local PingAccess provider.
#
# Usage (from the repository root):
#   make smoke-plan PINGACCESS_USERNAME=Administrator PINGACCESS_PASSWORD=...
#   make smoke-mutate PINGACCESS_USERNAME=Administrator PINGACCESS_PASSWORD=...
#   make smoke-destroy PINGACCESS_USERNAME=Administrator PINGACCESS_PASSWORD=...

SHELL := /bin/sh

DOCKER ?= docker
TERRAFORM ?= terraform
GO ?= go
COMPOSE_PROJECT_NAME ?= pingaccess-local
PA_PF_COMPOSE_FILE ?= compose.pingaccess-pingfederate.yaml
PA_PF_COMPOSE = $(DOCKER) compose --project-name $(COMPOSE_PROJECT_NAME) -f $(PA_PF_COMPOSE_FILE)
SMOKE_DIR ?= provider/examples/live-smoke
API_WEB_DIR ?= provider/examples/api-web-service
PF_PA_DIR ?= provider/examples/pingfederate-pingaccess
API_WEB_COMPOSE ?= $(API_WEB_DIR)/docker-compose.yaml
API_WEB_COMPOSE_PROJECT_NAME ?= api-web-service
DEV_DIR ?= .terraform-dev
PROVIDER_BINARY ?= $(DEV_DIR)/terraform-provider-pingaccess_v0.1.0.exe
GOCACHE ?= $(CURDIR)/.gocache-provider

# The example CLI config uses the checked-out development provider binary.
# Override this when the repository is in a different location or when using
# a customized Terraform CLI configuration.
TF_CLI_CONFIG_FILE ?= $(CURDIR)/$(SMOKE_DIR)/terraform.rc.example
PINGACCESS_BASE_URL ?= https://localhost:9000
PINGACCESS_INSECURE_SKIP_VERIFY ?= true
CHECK_REPLICA_ADMIN_STATUS ?= false
TEST_PREFIX ?= pa-live-smoke
APPLICATION_PREFIX ?= pa-demo
BACKEND_TARGET_HOST ?= host.docker.internal
PINGACCESS_ENGINE_ORIGIN ?=
API_WEB_ENGINE_ARGS = $(if $(strip $(PINGACCESS_ENGINE_ORIGIN)),-var="pingaccess_engine_origin=$(PINGACCESS_ENGINE_ORIGIN)")
API_WEB_TEST_ORIGIN ?= https://localhost
PINGACCESS_IMAGE ?= pingidentity/pingaccess:edge
PINGACCESS_ADMIN_HOST_PORT ?= 9000
PINGACCESS_ENGINE_HOST_PORT ?= 443
PINGACCESS_ENGINE_CONTAINER_PORT ?= 3000
SERVER_PROFILE_URL ?= https://github.com/pingidentity/pingidentity-server-profiles.git
SERVER_PROFILE_PATH ?= getting-started/pingaccess
PING_IDENTITY_ACCEPT_EULA ?= YES
PINGFEDERATE_IMAGE ?= pingidentity/pingfederate:edge
PINGFEDERATE_ADMIN_HOST_PORT ?= 9999
PINGFEDERATE_RUNTIME_HOST_PORT ?= 9031
PINGFEDERATE_RUNTIME_HOST ?= pf-demo.example.test
PINGFEDERATE_SERVER_PROFILE_PATH ?= getting-started/pingfederate
PING_STACK_STARTUP_TIMEOUT ?= 900
PF_PA_PROVIDER_MIRROR ?= $(CURDIR)/$(DEV_DIR)/provider-mirror
PF_PA_TF_CLI_CONFIG_FILE ?= $(CURDIR)/$(PF_PA_DIR)/terraform.rc.example
PF_PA_CERT_OUTPUT_DIR ?= $(CURDIR)/$(DEV_DIR)
BROWSER_CERT_OUTPUT_DIR ?= $(CURDIR)/$(DEV_DIR)/browser-cert

export TF_CLI_CONFIG_FILE
export PINGACCESS_USERNAME
export PINGACCESS_PASSWORD
export GOCACHE
export PINGACCESS_IMAGE PINGACCESS_ADMIN_HOST_PORT
export PINGACCESS_ENGINE_HOST_PORT PINGACCESS_ENGINE_CONTAINER_PORT
export PINGFEDERATE_IMAGE PINGFEDERATE_ADMIN_HOST_PORT PINGFEDERATE_RUNTIME_HOST_PORT
export PINGFEDERATE_RUNTIME_HOST SERVER_PROFILE_URL SERVER_PROFILE_PATH
export PINGFEDERATE_SERVER_PROFILE_PATH PING_IDENTITY_ACCEPT_EULA

TF_ARGS = -var="pingaccess_base_url=$(PINGACCESS_BASE_URL)" \
          -var="pingaccess_insecure_skip_verify=$(PINGACCESS_INSECURE_SKIP_VERIFY)" \
          -var="check_replica_admin_status=$(CHECK_REPLICA_ADMIN_STATUS)" \
          -var="test_prefix=$(TEST_PREFIX)"

.PHONY: help provider-build smoke-plan smoke-apply smoke-mutate smoke-destroy smoke-lifecycle api-web-validate api-web-plan api-web-apply api-web-test api-web-destroy pf-pa-init pf-pa-validate pf-pa-plan pf-pa-apply pf-pa-destroy export-pingfederate-certificates browser-cert-install browser-cert-uninstall demo-services-up demo-services-down pingaccess-start pingaccess-stop pingfederate-start pingfederate-stop pingaccess-stack-up pingaccess-stack-down pingaccess-demo-up pingaccess-demo-down check-ping-identity-devops check-pf-pa-runtime-port

# The combined example needs its own CLI config: it has the filesystem mirror
# entry required by terraform init in addition to the normal dev override.
pf-pa-init pf-pa-validate pf-pa-plan pf-pa-apply pf-pa-destroy: export TF_CLI_CONFIG_FILE = $(PF_PA_TF_CLI_CONFIG_FILE)

help:
	@echo "Targets:"
	@echo "  provider-build  Build the local Terraform provider binary"
	@echo "  provider-docs   Regenerate the Terraform schema reference"
	@echo "  provider-docs-check Check that the schema reference is current"
	@echo "  smoke-plan      Run the read-only live-service plan"
	@echo "  smoke-apply     Apply with mutations disabled (read-only fixture)"
	@echo "  smoke-mutate    Create the live-service smoke-test resources"
	@echo "  smoke-destroy   Destroy resources created by smoke-mutate"
	@echo "  smoke-lifecycle Create and then destroy the mutation fixtures"
	@echo "  demo-services-up   Start the API and web backend containers"
	@echo "  demo-services-down Stop the API and web backend containers"
	@echo "  api-web-validate Validate the API + web Terraform example"
	@echo "  api-web-plan    Plan API + web resources (no live changes)"
	@echo "  api-web-apply   Apply API + web resources to PingAccess"
	@echo "  api-web-test    Test the API and web applications through an engine listener"
	@echo "  api-web-destroy Destroy API + web resources from Terraform state"
	@echo "  pf-pa-init      Initialize the PingFederate + PingAccess Terraform example"
	@echo "  pf-pa-validate  Validate the PingFederate + PingAccess Terraform example"
	@echo "  pf-pa-plan      Plan the PingFederate + PingAccess OIDC setup"
	@echo "  pf-pa-apply     Apply the PingFederate + PingAccess OIDC setup"
	@echo "  pf-pa-destroy   Destroy the PingFederate + PingAccess example resources"
	@echo "  browser-cert-install Create a Windows-trusted SAN certificate for local browser testing"
	@echo "  browser-cert-uninstall Remove the local demo CA from the current user's Windows trust store"
	@echo "  pingaccess-start Start PingAccess in the shared Compose network"
	@echo "  pingaccess-stop  Stop PingAccess without removing its container"
	@echo "  pingfederate-start Start PingFederate in the shared Compose network"
	@echo "  pingfederate-stop  Stop PingFederate without removing its container"
	@echo "  pingaccess-stack-up Start PingAccess and PingFederate on a shared Compose network"
	@echo "  pingaccess-stack-down Stop both identity containers without removing them"
	@echo "  pingaccess-demo-up Start the identity stack and API/web demo backends"
	@echo "  pingaccess-demo-down Stop the identity stack and demo backend containers"
	@echo ""
	@echo "Set PINGACCESS_USERNAME and PINGACCESS_PASSWORD for Terraform smoke tests."
	@echo "Set PING_IDENTITY_DEVOPS_USER and PING_IDENTITY_DEVOPS_KEY for PingAccess/PingFederate Docker."

provider-build:
	$(GO) -C provider build -o "../$(PROVIDER_BINARY)" .

.PHONY: provider-docs provider-docs-check
provider-docs:
	$(GO) -C provider run ./cmd/generate-docs

provider-docs-check:
	$(GO) -C provider run ./cmd/generate-docs -check

smoke-plan: provider-build
	$(TERRAFORM) -chdir=$(SMOKE_DIR) plan $(TF_ARGS)

smoke-apply: provider-build
	$(TERRAFORM) -chdir=$(SMOKE_DIR) apply $(TF_ARGS)

smoke-mutate: provider-build
	$(TERRAFORM) -chdir=$(SMOKE_DIR) apply $(TF_ARGS) -var="enable_mutations=true"

smoke-destroy: provider-build
	$(TERRAFORM) -chdir=$(SMOKE_DIR) destroy $(TF_ARGS) -var="enable_mutations=true"

smoke-lifecycle:
	+$(MAKE) smoke-mutate
	+$(MAKE) smoke-destroy

demo-services-up:
	$(DOCKER) compose --project-name $(API_WEB_COMPOSE_PROJECT_NAME) -f $(API_WEB_COMPOSE) up -d --build

demo-services-down:
	$(DOCKER) compose --project-name $(API_WEB_COMPOSE_PROJECT_NAME) -f $(API_WEB_COMPOSE) down

api-web-validate: provider-build
	$(TERRAFORM) -chdir=$(API_WEB_DIR) validate

api-web-plan: provider-build
	$(TERRAFORM) -chdir=$(API_WEB_DIR) plan -var="enable_mutations=true" -var="application_prefix=$(APPLICATION_PREFIX)" -var="backend_target_host=$(BACKEND_TARGET_HOST)" $(API_WEB_ENGINE_ARGS)

api-web-apply: provider-build
	$(TERRAFORM) -chdir=$(API_WEB_DIR) apply -var="enable_mutations=true" -var="application_prefix=$(APPLICATION_PREFIX)" -var="backend_target_host=$(BACKEND_TARGET_HOST)" $(API_WEB_ENGINE_ARGS)

api-web-test:
	$(GO) -C provider run ./examples/api-web-service/smoketest --origin="$(API_WEB_TEST_ORIGIN)" --prefix="$(APPLICATION_PREFIX)"

api-web-destroy: provider-build
	$(TERRAFORM) -chdir=$(API_WEB_DIR) destroy -var="enable_mutations=true" -var="application_prefix=$(APPLICATION_PREFIX)" -var="backend_target_host=$(BACKEND_TARGET_HOST)" $(API_WEB_ENGINE_ARGS)

ifeq ($(OS),Windows_NT)
pf-pa-init: provider-build
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/prepare-pingaccess-mirror.ps1 -ProviderBinary "$(PROVIDER_BINARY)" -MirrorRoot "$(PF_PA_PROVIDER_MIRROR)" -Platform "windows_amd64"
	$(TERRAFORM) -chdir=$(PF_PA_DIR) init
else
pf-pa-init: provider-build
	mkdir -p "$(PF_PA_PROVIDER_MIRROR)/registry.terraform.io/local/pingaccess/0.1.0/linux_amd64"
	cp "$(PROVIDER_BINARY)" "$(PF_PA_PROVIDER_MIRROR)/registry.terraform.io/local/pingaccess/0.1.0/linux_amd64/terraform-provider-pingaccess_v0.1.0"
	$(TERRAFORM) -chdir=$(PF_PA_DIR) init
endif

pf-pa-validate: provider-build
	$(TERRAFORM) -chdir=$(PF_PA_DIR) validate

PF_PA_CONNECTION_ARGS = \
	-var="pingaccess_base_url=https://localhost:$(PINGACCESS_ADMIN_HOST_PORT)" \
	-var="pingfederate_admin_url=https://localhost:$(PINGFEDERATE_ADMIN_HOST_PORT)" \
	-var="pingfederate_admin_host=pingfederate" \
	-var="pingfederate_admin_port=9999" \
	-var="pingfederate_runtime_host=$(PINGFEDERATE_RUNTIME_HOST)" \
	-var="pingfederate_runtime_port=9031" \
	-var="pingfederate_admin_certificate_file=$(PF_PA_CERT_OUTPUT_DIR)/pingfederate-admin.pem" \
	-var="pingfederate_runtime_certificate_file=$(PF_PA_CERT_OUTPUT_DIR)/pingfederate-runtime.pem" \
	-var="use_browser_certificate=true" \
	-var="browser_certificate_pfx_file=$(BROWSER_CERT_OUTPUT_DIR)/pingaccess-local-leaf.pfx" \
	-var="browser_certificate_pfx_password=changeit"

ifeq ($(OS),Windows_NT)
check-pf-pa-runtime-port:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-pf-pa-runtime-port.ps1 -RuntimeHostPort "$(PINGFEDERATE_RUNTIME_HOST_PORT)"
else
check-pf-pa-runtime-port:
	@test "$(PINGFEDERATE_RUNTIME_HOST_PORT)" = "9031" || { echo "The PF runtime host port must remain 9031 so the OIDC issuer URL is reachable from the browser."; exit 2; }
endif

ifeq ($(OS),Windows_NT)
export-pingfederate-certificates: check-pf-pa-runtime-port
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/export-pingfederate-certificates.ps1 -AdminHostPort "$(PINGFEDERATE_ADMIN_HOST_PORT)" -RuntimeHostPort "$(PINGFEDERATE_RUNTIME_HOST_PORT)" -OutputDirectory "$(PF_PA_CERT_OUTPUT_DIR)" -RuntimeServerName "$(PINGFEDERATE_RUNTIME_HOST)"
else
export-pingfederate-certificates: check-pf-pa-runtime-port
	set -e; mkdir -p "$(PF_PA_CERT_OUTPUT_DIR)"; \
	openssl s_client -connect "localhost:$(PINGFEDERATE_ADMIN_HOST_PORT)" -servername pingfederate -showcerts </dev/null 2>/dev/null | openssl x509 -out "$(PF_PA_CERT_OUTPUT_DIR)/pingfederate-admin.pem"; \
	openssl s_client -connect "localhost:$(PINGFEDERATE_RUNTIME_HOST_PORT)" -servername "$(PINGFEDERATE_RUNTIME_HOST)" -showcerts </dev/null 2>/dev/null | openssl x509 -out "$(PF_PA_CERT_OUTPUT_DIR)/pingfederate-runtime.pem"
endif

pf-pa-plan: provider-build export-pingfederate-certificates
	$(TERRAFORM) -chdir=$(PF_PA_DIR) plan -var="enable_mutations=true" $(PF_PA_CONNECTION_ARGS)

pf-pa-apply: provider-build export-pingfederate-certificates
	$(TERRAFORM) -chdir=$(PF_PA_DIR) apply -var="enable_mutations=true" $(PF_PA_CONNECTION_ARGS)

pf-pa-destroy: provider-build check-pf-pa-runtime-port
	$(TERRAFORM) -chdir=$(PF_PA_DIR) destroy -var="enable_mutations=true" $(PF_PA_CONNECTION_ARGS)

ifeq ($(OS),Windows_NT)
browser-cert-install:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install-local-browser-certificate.ps1 -OutputDirectory "$(BROWSER_CERT_OUTPUT_DIR)"

browser-cert-uninstall:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install-local-browser-certificate.ps1 -OutputDirectory "$(BROWSER_CERT_OUTPUT_DIR)" -Uninstall
else
browser-cert-install:
	@echo "browser-cert-install is supported on Windows only (it installs into Cert:\\CurrentUser\\Root)."; exit 2

browser-cert-uninstall:
	@echo "browser-cert-uninstall is supported on Windows only."; exit 2
endif

ifeq ($(OS),Windows_NT)
check-ping-identity-devops:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-ping-identity-devops.ps1
else
check-ping-identity-devops:
	@test -n "$${PING_IDENTITY_DEVOPS_USER:-}" || { echo "Set PING_IDENTITY_DEVOPS_USER before starting PingAccess/PingFederate."; exit 2; }
	@test -n "$${PING_IDENTITY_DEVOPS_KEY:-}" || { echo "Set PING_IDENTITY_DEVOPS_KEY before starting PingAccess/PingFederate."; exit 2; }
endif

pingaccess-start: check-ping-identity-devops
	$(PA_PF_COMPOSE) up -d --wait --wait-timeout $(PING_STACK_STARTUP_TIMEOUT) pingaccess

pingaccess-stop:
	$(PA_PF_COMPOSE) stop pingaccess

pingfederate-start: check-ping-identity-devops
	$(PA_PF_COMPOSE) up -d --wait --wait-timeout $(PING_STACK_STARTUP_TIMEOUT) pingfederate

pingfederate-stop:
	$(PA_PF_COMPOSE) stop pingfederate

pingaccess-stack-up: check-ping-identity-devops
	$(PA_PF_COMPOSE) up -d --wait --wait-timeout $(PING_STACK_STARTUP_TIMEOUT) pingaccess pingfederate

pingaccess-stack-down:
	$(PA_PF_COMPOSE) stop pingaccess pingfederate

pingaccess-demo-up: pingaccess-stack-up demo-services-up

pingaccess-demo-down:
	$(PA_PF_COMPOSE) stop pingaccess pingfederate
	$(MAKE) demo-services-down
