param(
    [Parameter(Mandatory = $true)] [string] $ContainerName,
    [Parameter(Mandatory = $true)] [string] $Image,
    [Parameter(Mandatory = $true)] [int] $AdminHostPort,
    [Parameter(Mandatory = $true)] [int] $RuntimeHostPort,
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
        Write-Output "PingFederate container '$ContainerName' is already running."
        $runtimeMapping = & docker port $ContainerName '9031/tcp' 2>$null
        if ([string]::IsNullOrWhiteSpace(($runtimeMapping -join ''))) {
            Write-Warning "This existing container does not publish PingFederate Runtime port 9031. Docker cannot add a port mapping to an existing container; use a new container name or recreate it after preserving anything you need."
        }
        exit 0
    }

    & docker start $ContainerName
    $startExitCode = $LASTEXITCODE
    if ($startExitCode -ne 0) {
        exit $startExitCode
    }
    $runtimeMapping = & docker port $ContainerName '9031/tcp' 2>$null
    if ([string]::IsNullOrWhiteSpace(($runtimeMapping -join ''))) {
        Write-Warning "This existing container does not publish PingFederate Runtime port 9031. Docker cannot add a port mapping to an existing container; use a new container name or recreate it after preserving anything you need."
    }
    exit $startExitCode
}

if ([string]::IsNullOrWhiteSpace($env:PING_IDENTITY_DEVOPS_USER)) {
    throw 'Set PING_IDENTITY_DEVOPS_USER before starting PingFederate.'
}
if ([string]::IsNullOrWhiteSpace($env:PING_IDENTITY_DEVOPS_KEY)) {
    throw 'Set PING_IDENTITY_DEVOPS_KEY before starting PingFederate.'
}

$dockerArgs = @(
    'run',
    '--name', $ContainerName,
    '--publish', "$($AdminHostPort):9999",
    '--publish', "$($RuntimeHostPort):9031",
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
