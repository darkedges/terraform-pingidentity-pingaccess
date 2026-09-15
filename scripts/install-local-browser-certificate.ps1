param(
    [string]$OutputDirectory = ".terraform-dev\browser-cert",

    [string[]]$DnsName = @(
        "pf-demo.example.test",
        "web.example.test",
        "api.example.test",
        "localhost"
    ),

    [switch]$Uninstall
)

$ErrorActionPreference = "Stop"

$resolvedOutputDirectory = [System.IO.Path]::GetFullPath($OutputDirectory)
$caCerPath = Join-Path $resolvedOutputDirectory "pingaccess-local-ca.cer"
$caPfxPath = Join-Path $resolvedOutputDirectory "pingaccess-local-ca.pfx"
$leafPfxPath = Join-Path $resolvedOutputDirectory "pingaccess-local-leaf.pfx"
$leafPemPath = Join-Path $resolvedOutputDirectory "pingaccess-local-leaf.pem"
$leafCerPath = Join-Path $resolvedOutputDirectory "pingaccess-local-leaf.cer"
$markerPath = Join-Path $resolvedOutputDirectory "dns-names.txt"
$subject = "CN=PingAccess local development CA"
$leafSubject = "CN=$($DnsName[0])"

function Get-InstalledRoot {
    Get-ChildItem Cert:\CurrentUser\Root | Where-Object { $_.Subject -eq $subject } | Select-Object -First 1
}

if ($Uninstall) {
    $installedRoot = Get-InstalledRoot
    if ($null -ne $installedRoot) {
        Remove-Item -LiteralPath $installedRoot.PSPath -Force
        Write-Output "Removed $($installedRoot.Thumbprint) from the current user's Trusted Root store."
    }
    else {
        Write-Output "No PingAccess local development CA was installed for the current user."
    }
    exit 0
}

if (-not (Get-Command New-SelfSignedCertificate -ErrorAction SilentlyContinue)) {
    throw "New-SelfSignedCertificate is required (Windows PowerShell 5+ or PowerShell 7 on Windows)."
}

[System.IO.Directory]::CreateDirectory($resolvedOutputDirectory) | Out-Null
$existingRoot = Get-InstalledRoot
$ca = $null
if ($null -ne $existingRoot -and (Test-Path -LiteralPath $caCerPath)) {
    $ca = $existingRoot
}
else {
    $ca = New-SelfSignedCertificate `
        -Type Custom `
        -Subject $subject `
        -FriendlyName "PingAccess local development CA" `
        -CertStoreLocation Cert:\CurrentUser\My `
        -KeyAlgorithm RSA `
        -KeyLength 3072 `
        -HashAlgorithm SHA256 `
        -KeyUsage CertSign, CRLSign, DigitalSignature `
        -TextExtension @("2.5.29.19={text}CA=true&pathlength=1") `
        -NotAfter (Get-Date).AddYears(5)

    Export-Certificate -Cert $ca -FilePath $caCerPath -Type CERT | Out-Null
    Export-PfxCertificate -Cert $ca -FilePath $caPfxPath -Password (ConvertTo-SecureString -String "changeit" -AsPlainText -Force) | Out-Null
}

if ($null -eq (Get-InstalledRoot | Where-Object Thumbprint -eq $ca.Thumbprint)) {
    Import-Certificate -FilePath $caCerPath -CertStoreLocation Cert:\CurrentUser\Root | Out-Null
    Write-Output "Installed the local CA in the current user's Trusted Root store."
}

$leaf = New-SelfSignedCertificate `
    -Type Custom `
    -Subject $leafSubject `
    -FriendlyName "PingAccess local browser certificate" `
    -DnsName $DnsName `
    -Signer $ca `
    -CertStoreLocation Cert:\CurrentUser\My `
    -KeyAlgorithm RSA `
    -KeyLength 2048 `
    -HashAlgorithm SHA256 `
    -KeyUsage DigitalSignature, KeyEncipherment `
    -TextExtension @("2.5.29.37={text}1.3.6.1.5.5.7.3.1") `
    -NotAfter (Get-Date).AddYears(2)

Export-PfxCertificate -Cert $leaf -FilePath $leafPfxPath -Password (ConvertTo-SecureString -String "changeit" -AsPlainText -Force) | Out-Null
Export-Certificate -Cert $leaf -FilePath $leafCerPath -Type CERT | Out-Null
$der = $leaf.Export([System.Security.Cryptography.X509Certificates.X509ContentType]::Cert)
$pemBody = [Convert]::ToBase64String($der, [Base64FormattingOptions]::InsertLineBreaks)
[System.IO.File]::WriteAllText($leafPemPath, "-----BEGIN CERTIFICATE-----`r`n$pemBody`r`n-----END CERTIFICATE-----`r`n", [System.Text.Encoding]::ASCII)
[System.IO.File]::WriteAllLines($markerPath, $DnsName)

Write-Output "Local browser certificate created for: $($DnsName -join ', ')"
Write-Output "CA certificate: $caCerPath"
Write-Output "Leaf PFX (password: changeit): $leafPfxPath"
Write-Output "Leaf PEM: $leafPemPath"
Write-Output "The leaf PFX must still be configured on the PingAccess/PingFederate HTTPS listeners."
