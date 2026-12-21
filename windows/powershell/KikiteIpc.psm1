<#
.SYNOPSIS
    PowerShell client module for the Kikite Desktop IPC Protocol v1.
.DESCRIPTION
    Native Windows PowerShell 5.1+ and PowerShell 7+ client for Kikite's local
    HTTP/JSON + Server-Sent Events (SSE) IPC bridge. Zero external dependencies.
#>

$script:DefaultUrl = 'http://127.0.0.1:47823'

function Get-KikitePropertyValue {
    param(
        $Object,
        [string]$Name
    )

    if ($null -eq $Object) {
        return $null
    }
    if ($Object -is [System.Collections.IDictionary]) {
        if ($Object.Contains($Name)) {
            return $Object[$Name]
        }
        return $null
    }
    $prop = $Object.PSObject.Properties[$Name]
    if ($null -ne $prop) {
        return $prop.Value
    }
    return $null
}

function Format-KikiteBaseUrl {
    param([string]$RawUrl)
    $u = $RawUrl.Trim().TrimEnd('/')
    if ($u -notmatch '^[a-zA-Z][a-zA-Z0-9+.-]*://') {
        $u = "http://$u"
    }
    return $u
}

function Get-KikiteIpcUrl {
    <#
    .SYNOPSIS
        Resolves the Kikite IPC base URL.
    .DESCRIPTION
        Resolution order:
        1. Explicit -Url parameter
        2. KIKITE_IPC_URL environment variable
        3. Discovery file at %LOCALAPPDATA%\kikite\ipc.json (fallback %APPDATA%)
        4. Default loopback URL (http://127.0.0.1:47823)
    #>
    [CmdletBinding()]
    [OutputType([string])]
    param(
        [string]$Url
    )

    if (-not [string]::IsNullOrWhiteSpace($Url)) {
        return Format-KikiteBaseUrl -RawUrl $Url
    }
    if (-not [string]::IsNullOrWhiteSpace($env:KIKITE_IPC_URL)) {
        return Format-KikiteBaseUrl -RawUrl $env:KIKITE_IPC_URL
    }

    $baseDir = if (-not [string]::IsNullOrWhiteSpace($env:LOCALAPPDATA)) {
        $env:LOCALAPPDATA
    } else {
        $env:APPDATA
    }

    if (-not [string]::IsNullOrWhiteSpace($baseDir)) {
        $discPath = Join-Path (Join-Path $baseDir 'kikite') 'ipc.json'
        if (Test-Path -LiteralPath $discPath) {
            try {
                $data = Get-Content -LiteralPath $discPath -Raw -Encoding UTF8 | ConvertFrom-Json
                if ($null -ne $data) {
                    $discUrl = Get-KikitePropertyValue -Object $data -Name 'url'
                    if (-not [string]::IsNullOrWhiteSpace([string]$discUrl)) {
                        return ([string]$discUrl).Trim().TrimEnd('/')
                    }
                    $discHost = Get-KikitePropertyValue -Object $data -Name 'host'
                    $discPort = Get-KikitePropertyValue -Object $data -Name 'port'
                    if (-not [string]::IsNullOrWhiteSpace([string]$discHost) -and $null -ne $discPort) {
                        return ("http://{0}:{1}" -f ([string]$discHost).Trim(), $discPort).TrimEnd('/')
                    }
                }
            } catch {
                # Fall through to default URL
            }
        }
    }

    return $script:DefaultUrl
}

function Get-KikiteHealth {
    <#
    .SYNOPSIS
        Checks Kikite IPC liveness and protocol version via GET /health.
    #>
    [CmdletBinding()]
    param(
        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    Invoke-RestMethod -Uri "$base/health" -Method Get -TimeoutSec 3
}

function Get-KikiteState {
    <#
    .SYNOPSIS
        Fetches the current Kikite playback snapshot via GET /state.
    #>
    [CmdletBinding()]
    param(
        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    Invoke-RestMethod -Uri "$base/state" -Method Get -TimeoutSec 3
}

function Get-KikiteLivePosition {
    <#
    .SYNOPSIS
        Computes the live interpolated playback position in milliseconds.
    .DESCRIPTION
        Implements the IPC v1 interpolation formula without polling:
        livePositionMs = min(durationMs, positionMs + (nowMs - positionUpdatedAtMs) * speed)
        When playback is paused, returns positionMs clamped to track bounds.
    .EXAMPLE
        Get-KikiteState | Get-KikiteLivePosition
    .EXAMPLE
        $posMs = Get-KikiteLivePosition -State $state
        [TimeSpan]::FromMilliseconds($posMs).ToString('mm\:ss')
    #>
    [CmdletBinding()]
    [OutputType([long])]
    param(
        [Parameter(Position = 0, ValueFromPipeline = $true)]
        $State,

        [Nullable[long]]$NowMs = $null,

        [string]$Url
    )

    process {
        $snapshot = $State
        if ($null -eq $snapshot) {
            $snapshot = Get-KikiteState -Url $Url
        }
        if ($null -eq $snapshot) {
            return [long]0
        }

        $rawPos = Get-KikitePropertyValue -Object $snapshot -Name 'positionMs'
        $posMs = 0.0
        if ($null -ne $rawPos) {
            $posMs = [double]$rawPos
        }

        $rawDuration = Get-KikitePropertyValue -Object $snapshot -Name 'durationMs'
        $trackObj = Get-KikitePropertyValue -Object $snapshot -Name 'track'
        $trackDuration = Get-KikitePropertyValue -Object $trackObj -Name 'durationMs'

        $durationMs = 0.0
        if ($null -ne $rawDuration -and [double]$rawDuration -gt 0.0) {
            $durationMs = [double]$rawDuration
        } elseif ($null -ne $trackDuration -and [double]$trackDuration -gt 0.0) {
            $durationMs = [double]$trackDuration
        }

        $liveMs = $posMs
        $isPlaying = [bool](Get-KikitePropertyValue -Object $snapshot -Name 'playing')
        $rawUpdatedAt = Get-KikitePropertyValue -Object $snapshot -Name 'positionUpdatedAtMs'
        $updatedAtMs = 0L
        if ($null -ne $rawUpdatedAt) {
            $updatedAtMs = [long]$rawUpdatedAt
        }

        if ($isPlaying -and $updatedAtMs -gt 0L) {
            $currentMs = if ($null -ne $NowMs) {
                [double]$NowMs.Value
            } else {
                [double][DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
            }

            $elapsedMs = $currentMs - [double]$updatedAtMs
            if ($elapsedMs -lt 0.0) {
                $elapsedMs = 0.0
            }

            $rawSpeed = Get-KikitePropertyValue -Object $snapshot -Name 'speed'
            $speed = 1.0
            if ($null -ne $rawSpeed -and [double]$rawSpeed -gt 0.0) {
                $speed = [double]$rawSpeed
            }

            $liveMs = $posMs + ($elapsedMs * $speed)
        }

        if ($liveMs -lt 0.0) {
            $liveMs = 0.0
        }
        if ($durationMs -gt 0.0 -and $liveMs -gt $durationMs) {
            $liveMs = $durationMs
        }

        return [long][Math]::Round($liveMs)
    }
}

function Watch-KikiteState {
    <#
    .SYNOPSIS
        Streams real-time Kikite playback state updates over Server-Sent Events (GET /events).
    .DESCRIPTION
        Zero-polling SSE client using System.Net.Http.HttpClient (compatible with both
        Windows PowerShell 5.1 and PowerShell 7+). Yields parsed state objects to the
        pipeline whenever playback state changes.
    .EXAMPLE
        Watch-KikiteState | ForEach-Object {
            if ($_.track) { "$($_.track.artist) - $($_.track.title)" }
        }
    .EXAMPLE
        Watch-KikiteState -Reconnect | ForEach-Object {
            $pos = Get-KikiteLivePosition -State $_
            Write-Host "$($_.track.title) @ $([TimeSpan]::FromMilliseconds($pos).ToString('mm\:ss'))"
        }
    #>
    [CmdletBinding()]
    param(
        [string]$Url,

        [switch]$Reconnect,

        [ValidateRange(100, 60000)]
        [int]$ReconnectDelayMs = 2000,

        [ValidateRange(0, [int]::MaxValue)]
        [int]$MaxEvents = 0
    )

    if (-not ('System.Net.Http.HttpClient' -as [type])) {
        Add-Type -AssemblyName System.Net.Http
    }

    $emitted = 0

    while ($true) {
        $handler = $null
        $client = $null
        $request = $null
        $response = $null
        $stream = $null
        $reader = $null

        try {
            $base = Get-KikiteIpcUrl -Url $Url
            $eventsUri = "$base/events"

            # Never route local loopback IPC traffic through a system/VPN proxy.
            $handler = New-Object System.Net.Http.HttpClientHandler
            $handler.UseProxy = $false
            $client = New-Object System.Net.Http.HttpClient($handler)
            $client.Timeout = [System.Threading.Timeout]::InfiniteTimeSpan

            $request = New-Object System.Net.Http.HttpRequestMessage(
                [System.Net.Http.HttpMethod]::Get,
                $eventsUri
            )
            $null = $request.Headers.Accept.TryParseAdd('text/event-stream')

            $sendTask = $client.SendAsync(
                $request,
                [System.Net.Http.HttpCompletionOption]::ResponseHeadersRead
            )
            while (-not $sendTask.IsCompleted) {
                try {
                    $null = $sendTask.Wait(250)
                } catch [System.AggregateException] {
                    break
                }
            }
            $response = $sendTask.GetAwaiter().GetResult()
            $null = $response.EnsureSuccessStatusCode()

            $streamTask = $response.Content.ReadAsStreamAsync()
            while (-not $streamTask.IsCompleted) {
                try {
                    $null = $streamTask.Wait(250)
                } catch [System.AggregateException] {
                    break
                }
            }
            $stream = $streamTask.GetAwaiter().GetResult()
            $reader = New-Object System.IO.StreamReader($stream, [System.Text.Encoding]::UTF8)

            $eventName = ''
            $dataLines = New-Object 'System.Collections.Generic.List[string]'

            while ($true) {
                $readTask = $reader.ReadLineAsync()
                while (-not $readTask.IsCompleted) {
                    try {
                        $null = $readTask.Wait(250)
                    } catch [System.AggregateException] {
                        break
                    }
                }
                $line = $readTask.GetAwaiter().GetResult()

                if ($null -eq $line) {
                    break
                }

                if ($line.Length -eq 0) {
                    if ($dataLines.Count -gt 0) {
                        if ([string]::IsNullOrEmpty($eventName) -or $eventName -eq 'state' -or $eventName -eq 'message') {
                            $payload = [string]::Join("`n", $dataLines.ToArray())
                            try {
                                $stateObj = $payload | ConvertFrom-Json
                            } catch {
                                Write-Verbose "Skipping malformed SSE payload: $($_.Exception.Message)"
                                $stateObj = $null
                            }

                            if ($null -ne $stateObj) {
                                $stateObj
                                $emitted++
                                if ($MaxEvents -gt 0 -and $emitted -ge $MaxEvents) {
                                    return
                                }
                            }
                        }
                        $dataLines.Clear()
                    }
                    $eventName = ''
                    continue
                }

                if ($line.StartsWith(':')) {
                    # Keepalive or SSE comment
                    continue
                }

                if ($line.StartsWith('event:')) {
                    $eventName = $line.Substring(6).Trim()
                } elseif ($line.StartsWith('data:')) {
                    $value = $line.Substring(5)
                    if ($value.StartsWith(' ')) {
                        $value = $value.Substring(1)
                    }
                    $dataLines.Add($value)
                }
            }
        } catch {
            if ($_.Exception -is [System.Management.Automation.PipelineStoppedException]) {
                throw
            }
            if (-not $Reconnect) {
                throw
            }
            Write-Verbose "Kikite SSE stream disconnected ($($_.Exception.Message)); retrying in ${ReconnectDelayMs}ms..."
        } finally {
            if ($null -ne $client) {
                try { $client.CancelPendingRequests() } catch { }
            }
            if ($null -ne $reader) { $reader.Dispose() }
            if ($null -ne $stream) { $stream.Dispose() }
            if ($null -ne $response) { $response.Dispose() }
            if ($null -ne $request) { $request.Dispose() }
            if ($null -ne $client) { $client.Dispose() }
            if ($null -ne $handler) { $handler.Dispose() }
        }

        if (-not $Reconnect) {
            break
        }

        # Sleep in short slices so Ctrl+C interrupts promptly
        $remainingMs = $ReconnectDelayMs
        while ($remainingMs -gt 0) {
            $slice = if ($remainingMs -gt 250) { 250 } else { $remainingMs }
            Start-Sleep -Milliseconds $slice
            $remainingMs -= $slice
        }
    }
}

function Send-KikiteControl {
    <#
    .SYNOPSIS
        Sends a playback or window control command via POST /control.
    #>
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]
        [ValidateSet(
            'play', 'pause', 'togglePlayPause', 'stop',
            'next', 'previous', 'seek', 'seekRelative',
            'volume', 'shuffle', 'repeat', 'speed',
            'toggleStar', 'playTrack', 'raiseWindow', 'toggleWindow'
        )]
        [string]$Action,

        $Value = $null,

        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    $payload = @{ action = $Action }
    if ($Action -eq 'playTrack') {
        if ($null -ne $Value) {
            $payload.trackId = [string]$Value
        }
    } elseif ($null -ne $Value) {
        $payload.value = $Value
    }
    $bodyJson = $payload | ConvertTo-Json -Compress
    $bodyBytes = [System.Text.Encoding]::UTF8.GetBytes($bodyJson)

    Invoke-RestMethod `
        -Uri "$base/control" `
        -Method Post `
        -ContentType 'application/json; charset=utf-8' `
        -Body $bodyBytes `
        -TimeoutSec 3
}

function Save-KikiteCover {
    <#
    .SYNOPSIS
        Downloads the current (or specified) track's cover art via GET /cover.
    #>
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]
        [string]$OutFile,

        [string]$TrackId,

        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    $qs = if ($TrackId) { '?trackId=' + [Uri]::EscapeDataString($TrackId) } else { '' }
    Invoke-WebRequest `
        -Uri "$base/cover$qs" `
        -Method Get `
        -OutFile $OutFile `
        -TimeoutSec 5 `
        -UseBasicParsing | Out-Null
    Get-Item -LiteralPath $OutFile
}

function Get-KikiteLyrics {
    <#
    .SYNOPSIS
        Fetches OpenSubsonic StructuredLyrics for the current (or specified) track via GET /lyrics.
    #>
    [CmdletBinding()]
    param(
        [string]$TrackId,

        [string]$Url
    )

    $base = Get-KikiteIpcUrl -Url $Url
    $qs = if ($TrackId) { '?trackId=' + [Uri]::EscapeDataString($TrackId) } else { '' }
    Invoke-RestMethod -Uri "$base/lyrics$qs" -Method Get -TimeoutSec 5
}

Export-ModuleMember -Function @(
    'Get-KikiteIpcUrl',
    'Get-KikiteHealth',
    'Get-KikiteState',
    'Get-KikiteLivePosition',
    'Watch-KikiteState',
    'Send-KikiteControl',
    'Save-KikiteCover',
    'Get-KikiteLyrics'
)
