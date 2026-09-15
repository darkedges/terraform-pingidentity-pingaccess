param(
    [Parameter(Mandatory = $true)]
    [string]$RuntimeHostPort
)

$ErrorActionPreference = "Stop"

if ($RuntimeHostPort -ne "9031") {
    [Console]::Error.WriteLine("The PF runtime host port must remain 9031 so the OIDC issuer URL is reachable from the browser.")
    exit 2
}
