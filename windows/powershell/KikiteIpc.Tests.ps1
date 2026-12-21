#Requires -Modules @{ ModuleName = 'Pester'; ModuleVersion = '5.0.0' }

BeforeAll {
    $modulePath = Join-Path $PSScriptRoot 'KikiteIpc.psm1'
    Import-Module -Name $modulePath -Force
}

Describe 'KikiteIpc Module Exports' {
    It 'Exports all public IPC v1 functions' {
        $exported = (Get-Module -Name 'KikiteIpc').ExportedFunctions.Keys
        $expected = @(
            'Get-KikiteIpcUrl',
            'Get-KikiteHealth',
            'Get-KikiteState',
            'Get-KikiteLivePosition',
            'Watch-KikiteState',
            'Send-KikiteControl',
            'Save-KikiteCover',
            'Get-KikiteLyrics'
        )
        foreach ($fn in $expected) {
            $exported | Should -Contain $fn
        }
    }
}

Describe 'Get-KikiteIpcUrl' {
    BeforeEach {
        $script:origIpcUrl = $env:KIKITE_IPC_URL
        $script:origLocalAppData = $env:LOCALAPPDATA
        $script:origAppData = $env:APPDATA

        $script:sandboxDir = Join-Path $TestDrive ([guid]::NewGuid().ToString('N'))
        New-Item -ItemType Directory -Path $script:sandboxDir -Force | Out-Null

        Remove-Item Env:\KIKITE_IPC_URL -ErrorAction SilentlyContinue
        $env:LOCALAPPDATA = $script:sandboxDir
        $env:APPDATA = $script:sandboxDir
    }

    AfterEach {
        if ($null -eq $script:origIpcUrl) {
            Remove-Item Env:\KIKITE_IPC_URL -ErrorAction SilentlyContinue
        } else {
            $env:KIKITE_IPC_URL = $script:origIpcUrl
        }

        if ($null -eq $script:origLocalAppData) {
            Remove-Item Env:\LOCALAPPDATA -ErrorAction SilentlyContinue
        } else {
            $env:LOCALAPPDATA = $script:origLocalAppData
        }

        if ($null -eq $script:origAppData) {
            Remove-Item Env:\APPDATA -ErrorAction SilentlyContinue
        } else {
            $env:APPDATA = $script:origAppData
        }
    }

    It 'Prefers explicit -Url over environment and discovery file and trims trailing slash' {
        $env:KIKITE_IPC_URL = 'http://127.0.0.1:49000'
        Get-KikiteIpcUrl -Url 'http://127.0.0.1:51234/' | Should -Be 'http://127.0.0.1:51234'
    }

    It 'Uses KIKITE_IPC_URL when -Url is omitted and trims trailing slash' {
        $env:KIKITE_IPC_URL = 'http://127.0.0.1:48111/'
        Get-KikiteIpcUrl | Should -Be 'http://127.0.0.1:48111'
    }

    It 'Reads url from %LOCALAPPDATA%\kikite\ipc.json when KIKITE_IPC_URL is unset' {
        $kikiteDir = Join-Path $script:sandboxDir 'kikite'
        New-Item -ItemType Directory -Path $kikiteDir -Force | Out-Null
        $discFile = Join-Path $kikiteDir 'ipc.json'
        @{
            protocolVersion = 1
            host            = '127.0.0.1'
            port            = 54321
            url             = 'http://127.0.0.1:54321/'
        } | ConvertTo-Json | Set-Content -LiteralPath $discFile -Encoding UTF8

        Get-KikiteIpcUrl | Should -Be 'http://127.0.0.1:54321'
    }

    It 'Falls back to default loopback URL when ipc.json does not exist' {
        Get-KikiteIpcUrl | Should -Be 'http://127.0.0.1:47823'
    }

    It 'Falls back to default loopback URL when ipc.json contains malformed JSON' {
        $kikiteDir = Join-Path $script:sandboxDir 'kikite'
        New-Item -ItemType Directory -Path $kikiteDir -Force | Out-Null
        $discFile = Join-Path $kikiteDir 'ipc.json'
        '{ not valid json' | Set-Content -LiteralPath $discFile -Encoding UTF8

        Get-KikiteIpcUrl | Should -Be 'http://127.0.0.1:47823'
    }

    It 'Falls back to default loopback URL when ipc.json lacks url and host/port' {
        $kikiteDir = Join-Path $script:sandboxDir 'kikite'
        New-Item -ItemType Directory -Path $kikiteDir -Force | Out-Null
        $discFile = Join-Path $kikiteDir 'ipc.json'
        '{"protocolVersion":1}' | Set-Content -LiteralPath $discFile -Encoding UTF8

        Get-KikiteIpcUrl | Should -Be 'http://127.0.0.1:47823'
    }
}

Describe 'Get-KikiteLivePosition' {
    It 'Interpolates live position when playing at 1.0x speed' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 42150
            positionUpdatedAtMs = 1766270400000
            durationMs          = 214000
            speed               = 1.0
        }

        $nowMs = 1766270405000 # +5000 ms
        Get-KikiteLivePosition -State $state -NowMs $nowMs | Should -Be 47150
    }

    It 'Accounts for non-1.0 playback speed' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 10000
            positionUpdatedAtMs = 1766270400000
            durationMs          = 214000
            speed               = 1.5
        }

        $nowMs = 1766270404000 # +4000 ms * 1.5 = +6000 ms
        Get-KikiteLivePosition -State $state -NowMs $nowMs | Should -Be 16000
    }

    It 'Clamps interpolated position to durationMs' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 210000
            positionUpdatedAtMs = 1766270400000
            durationMs          = 214000
            speed               = 1.0
        }

        $nowMs = 1766270420000 # +20000 ms would exceed 214000
        Get-KikiteLivePosition -State $state -NowMs $nowMs | Should -Be 214000
    }

    It 'Returns static positionMs without advancing when paused' {
        $state = [PSCustomObject]@{
            playing             = $false
            positionMs          = 42150
            positionUpdatedAtMs = 1766270400000
            durationMs          = 214000
            speed               = 1.0
        }

        $nowMs = 1766270460000 # +60000 ms later while paused
        Get-KikiteLivePosition -State $state -NowMs $nowMs | Should -Be 42150
    }

    It 'Does not move backwards when NowMs is earlier than positionUpdatedAtMs' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 30000
            positionUpdatedAtMs = 1766270405000
            durationMs          = 214000
            speed               = 1.0
        }

        $nowMs = 1766270400000 # 5s clock skew behind timestamp
        Get-KikiteLivePosition -State $state -NowMs $nowMs | Should -Be 30000
    }

    It 'Clamps negative positionMs to 0' {
        $state = [PSCustomObject]@{
            playing             = $false
            positionMs          = -500
            positionUpdatedAtMs = 1766270400000
            durationMs          = 214000
            speed               = 1.0
        }

        Get-KikiteLivePosition -State $state -NowMs 1766270400000 | Should -Be 0
    }

    It 'Accepts state objects from the pipeline' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 12000
            positionUpdatedAtMs = 1766270400000
            durationMs          = 180000
            speed               = 2.0
        }

        ($state | Get-KikiteLivePosition -NowMs 1766270401500) | Should -Be 15000
    }

    It 'Falls back to track.durationMs when top-level durationMs is 0' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 95000
            positionUpdatedAtMs = 1766270400000
            durationMs          = 0
            speed               = 1.0
            track               = [PSCustomObject]@{
                durationMs = 100000
            }
        }

        Get-KikiteLivePosition -State $state -NowMs 1766270410000 | Should -Be 100000
    }

    It 'Defaults speed to 1.0 and does not clamp when durationMs is 0' {
        $state = [PSCustomObject]@{
            playing             = $true
            positionMs          = 5000
            positionUpdatedAtMs = 1766270400000
            durationMs          = 0
        }

        Get-KikiteLivePosition -State $state -NowMs 1766270403000 | Should -Be 8000
    }

    It 'Accepts hashtable state snapshots safely under strict mode' {
        Set-StrictMode -Version Latest
        try {
            $state = @{
                playing             = $true
                positionMs          = 20000
                positionUpdatedAtMs = 1766270400000
                durationMs          = 60000
            }

            Get-KikiteLivePosition -State $state -NowMs 1766270402500 | Should -Be 22500
        } finally {
            Set-StrictMode -Off
        }
    }
}
