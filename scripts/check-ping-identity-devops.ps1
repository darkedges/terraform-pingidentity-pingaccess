$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($env:PING_IDENTITY_DEVOPS_USER)) {
    [Console]::Error.WriteLine("Set PING_IDENTITY_DEVOPS_USER before starting PingAccess/PingFederate.")
    exit 2
}

if ([string]::IsNullOrWhiteSpace($env:PING_IDENTITY_DEVOPS_KEY)) {
    [Console]::Error.WriteLine("Set PING_IDENTITY_DEVOPS_KEY before starting PingAccess/PingFederate.")
    exit 2
}
