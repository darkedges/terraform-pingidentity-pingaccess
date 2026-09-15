param(
    [Parameter(Mandatory = $true)] [string] $ContainerName,
    [Parameter(Mandatory = $true)] [string] $Image,
    [Parameter(Mandatory = $true)] [int] $AdminHostPort,
    [Parameter(Mandatory = $true)] [int] $EngineHostPort,
    [Parameter(Mandatory = $true)] [int] $EngineContainerPort,
    [Parameter(Mandatory = $true)] [string] $ServerProfileUrl,
    [Parameter(Mandatory = $true)] [string] $ServerProfilePath,
    [Parameter(Mandatory = $true)] [string] $AcceptEula
)

$ErrorActionPreference = 'Stop'

$null = & docker info --format '{{.ServerVersion}}' 2>$null
if ($LASTEXITCODE -ne 0) {
    throw 'Docker is unavailable. Start Docker Desktop and try again.'
}

$existingContainers = & docker container ls --all --filter "name=^/$($ContainerName)$" --format '{{.Names}}' 2>$null
if ($LASTEXITCODE -ne 0) {
    throw 'Unable to inspect Docker containers.'
}

if ($existingContainers -contains $ContainerName) {
    $status = & docker container inspect --format '{{.State.Status}}' $ContainerName
    if ($LASTEXITCODE -ne 0) {
        throw "Unable to inspect existing container '$ContainerName'."
    }

    if ($status -eq 'running') {
        Write-Output "PingAccess container '$ContainerName' is already running."
        exit 0
    }

    & docker start $ContainerName
    exit $LASTEXITCODE
}

if ([string]::IsNullOrWhiteSpace($env:PING_IDENTITY_DEVOPS_USER)) {
    throw 'Set PING_IDENTITY_DEVOPS_USER before starting PingAccess.'
}
if ([string]::IsNullOrWhiteSpace($env:PING_IDENTITY_DEVOPS_KEY)) {
    throw 'Set PING_IDENTITY_DEVOPS_KEY before starting PingAccess.'
}

$dockerArgs = @(
    'run',
    '--name', $ContainerName,
    '--publish', "$($AdminHostPort):9000",
    '--publish', "$($EngineHostPort):$($EngineContainerPort)",
    '--detach',
    '--env', "SERVER_PROFILE_URL=$ServerProfileUrl",
    '--env', "SERVER_PROFILE_PATH=$ServerProfilePath",
    '--env', "PING_IDENTITY_ACCEPT_EULA=$AcceptEula",
    '--env', 'PING_IDENTITY_DEVOPS_USER',
    '--env', 'PING_IDENTITY_DEVOPS_KEY',
    '--tmpfs', '/run/secrets',
    $Image
)

& docker @dockerArgs
exit $LASTEXITCODE
