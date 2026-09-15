param(
    [Parameter(Mandatory = $true)] [string] $ProviderBinary,
    [Parameter(Mandatory = $true)] [string] $MirrorRoot,
    [Parameter(Mandatory = $true)] [string] $Platform
)

$ErrorActionPreference = 'Stop'

$binaryPath = (Resolve-Path -LiteralPath $ProviderBinary).Path
$mirrorPath = Join-Path $MirrorRoot "registry.terraform.io/local/pingaccess/0.1.0/$Platform"
$null = New-Item -ItemType Directory -Path $mirrorPath -Force
$destination = Join-Path $mirrorPath 'terraform-provider-pingaccess_v0.1.0.exe'
Copy-Item -LiteralPath $binaryPath -Destination $destination -Force
Write-Output "Prepared local PingAccess provider mirror at $destination"
