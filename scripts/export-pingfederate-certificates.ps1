param(
    [Parameter(Mandatory = $true)]
    [string]$AdminHostPort,

    [Parameter(Mandatory = $true)]
    [string]$RuntimeHostPort,

    [Parameter(Mandatory = $true)]
    [string]$OutputDirectory,

    [string]$HostName = "localhost",

    [string]$AdminServerName = "pingfederate",

    [string]$RuntimeServerName = "pf-demo.example.test"
)

$ErrorActionPreference = "Stop"

function Export-RemoteCertificate {
    param(
        [Parameter(Mandatory = $true)]
        [string]$CertificateHost,

        [Parameter(Mandatory = $true)]
        [int]$Port,

        [Parameter(Mandatory = $true)]
        [string]$ServerName,

        [Parameter(Mandatory = $true)]
        [string]$Path
    )

    $tcp = [System.Net.Sockets.TcpClient]::new()
    $ssl = $null
    try {
        $tcp.Connect($CertificateHost, $Port)
        $validationCallback = [System.Net.Security.RemoteCertificateValidationCallback]{
            param($sender, $certificate, $chain, $sslPolicyErrors)
            return $true
        }
        $ssl = [System.Net.Security.SslStream]::new($tcp.GetStream(), $false, $validationCallback)
        $ssl.AuthenticateAsClient($ServerName)

        if ($null -eq $ssl.RemoteCertificate) {
            throw "The TLS listener on port $Port did not present a certificate."
        }

        $certificate = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($ssl.RemoteCertificate)
        $der = $certificate.Export([System.Security.Cryptography.X509Certificates.X509ContentType]::Cert)
        $pemBody = [Convert]::ToBase64String($der, [Base64FormattingOptions]::InsertLineBreaks)
        $pem = "-----BEGIN CERTIFICATE-----`r`n$pemBody`r`n-----END CERTIFICATE-----`r`n"
        [System.IO.File]::WriteAllText($Path, $pem, [System.Text.Encoding]::ASCII)
        Write-Output "Exported public TLS certificate from ${CertificateHost}:$Port to $Path"
    }
    finally {
        if ($null -ne $ssl) { $ssl.Dispose() }
        $tcp.Dispose()
    }
}

$resolvedOutputDirectory = [System.IO.Path]::GetFullPath($OutputDirectory)
[System.IO.Directory]::CreateDirectory($resolvedOutputDirectory) | Out-Null

Export-RemoteCertificate -CertificateHost $HostName -Port ([int]$AdminHostPort) -ServerName $AdminServerName -Path (Join-Path $resolvedOutputDirectory "pingfederate-admin.pem")
Export-RemoteCertificate -CertificateHost $HostName -Port ([int]$RuntimeHostPort) -ServerName $RuntimeServerName -Path (Join-Path $resolvedOutputDirectory "pingfederate-runtime.pem")
