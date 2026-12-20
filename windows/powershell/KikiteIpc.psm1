<#
.SYNOPSIS
    PowerShell client module for the Kikite Desktop IPC Protocol v1.
#>

$script:DefaultUrl = 'http://127.0.0.1:47823'

function Get-KikiteIpcUrl {
    [CmdletBinding()]
    param(
        [string]$Url
    )

    if ($Url) {
        return $Url.TrimEnd('/')
    }
    if ($env:KIKITE_IPC_URL) {
        return $env:KIKITE_IPC_URL.TrimEnd('/')
    }

    $baseDir = if ($env:LOCALAPPDATA) { $env:LOCALAPPDATA } else { $env:APPDATA }
    if ($baseDir) {
        $discPath = Join-Path $baseDir 'kikite\ipc.json'
        if (Test-Path -LiteralPath $discPath) {
            try {
                $data = Get-Content -LiteralPath $discPath -Raw -Encoding UTF8 | ConvertFrom-Json
                if ($data.url) {
                    return ([string]$data.url).TrimEnd('/')
                }
            } catch {
                # Fall through to default URL
            }
        }
    }

    return $script:DefaultUrl
}

function Get-KikiteHealth {
    [CmdletBinding()]
    param(
        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    Invoke-RestMethod -Uri "$base/health" -Method Get -TimeoutSec 3
}

function Get-KikiteState {
    [CmdletBinding()]
    param(
        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    Invoke-RestMethod -Uri "$base/state" -Method Get -TimeoutSec 3
}

function Send-KikiteControl {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]
        [ValidateSet(
            'play', 'pause', 'togglePlayPause', 'stop',
            'next', 'previous', 'seek', 'seekRelative',
            'volume', 'shuffle', 'repeat', 'speed',
            'toggleStar', 'raiseWindow', 'toggleWindow'
        )]
        [string]$Action,

        $Value = $null,

        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    $payload = @{ action = $Action }
    if ($null -ne $Value) {
        $payload.value = $Value
    }
    $body = $payload | ConvertTo-Json -Compress
    Invoke-RestMethod `
        -Uri "$base/control" `
        -Method Post `
        -ContentType 'application/json' `
        -Body $body `
        -TimeoutSec 3
}

function Save-KikiteCover {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]
        [string]$OutFile,

        [string]$TrackId,

        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    $qs = if ($TrackId) { '?trackId=' + [Uri]::EscapeDataString($TrackId) } else { '' }
    Invoke-WebRequest -Uri "$base/cover$qs" -Method Get -OutFile $OutFile -TimeoutSec 5 | Out-Null
    Get-Item -LiteralPath $OutFile
}

function Get-KikiteLyrics {
    [CmdletBinding()]
    param(
        [string]$TrackId,

        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    $qs = if ($TrackId) { '?trackId=' + [Uri]::EscapeDataString($TrackId) } else { '' }
    Invoke-RestMethod -Uri "$base/lyrics$qs" -Method Get -TimeoutSec 5
}

Export-ModuleMember -Function `
    Get-KikiteIpcUrl, `
    Get-KikiteHealth, `
    Get-KikiteState, `
    Send-KikiteControl, `
    Save-KikiteCover, `
    Get-KikiteLyrics
