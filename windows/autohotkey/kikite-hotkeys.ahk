#Requires AutoHotkey v2.0
#SingleInstance Force

; Global hotkeys for Kikite Desktop IPC v1 (Windows)
; Direct WinHTTP calls to local IPC: zero external dependencies, instant (<2ms), no console flash.
; Auto-discovers %LOCALAPPDATA%\kikite\ipc.json with fallback to http://127.0.0.1:47823.

A_IconTip := "Kikite Global Hotkeys"

GetKikiteIpcUrl() {
    envUrl := Trim(EnvGet("KIKITE_IPC_URL"))
    if (envUrl != "")
        return RTrim(envUrl, "/")

    baseDir := EnvGet("LOCALAPPDATA")
    if (baseDir = "")
        baseDir := EnvGet("APPDATA")

    if (baseDir != "") {
        discFile := baseDir "\kikite\ipc.json"
        if FileExist(discFile) {
            try {
                content := FileRead(discFile, "UTF-8")
                if RegExMatch(content, '"url"\s*:\s*"([^"]+)"', &m)
                    return RTrim(m[1], "/")
            }
        }
    }
    return "http://127.0.0.1:47823"
}

GetKikiteStateJson() {
    url := GetKikiteIpcUrl() "/state"
    try {
        http := ComObject("WinHttp.WinHttpRequest.5.1")
        http.SetTimeouts(500, 500, 1000, 1000)
        http.Open("GET", url, false)
        http.Send()
        if (http.Status = 200)
            return http.ResponseText
    } catch {
        ; Kikite is not running; ignore silently.
    }
    return ""
}

SendKikiteControl(action, valueJson := "") {
    url := GetKikiteIpcUrl() "/control"
    body := valueJson != ""
        ? '{"action":"' action '","value":' valueJson '}'
        : '{"action":"' action '"}'

    try {
        http := ComObject("WinHttp.WinHttpRequest.5.1")
        http.SetTimeouts(500, 500, 1000, 1000)
        http.Open("POST", url, false)
        http.SetRequestHeader("Content-Type", "application/json")
        http.Send(body)
        return http.Status = 200
    } catch {
        ; Kikite is not running; ignore silently.
        return false
    }
}

AdjustKikiteVolume(delta) {
    stateJson := GetKikiteStateJson()
    if (stateJson = "")
        return

    if RegExMatch(stateJson, '"volume"\s*:\s*([0-9]+(?:\.[0-9]+)?)', &m) {
        current := Number(m[1])
        nextVol := Round(Max(0.0, Min(1.0, current + delta)), 2)
        SendKikiteControl("volume", Format("{:.2f}", nextVol))
    }
}

; --- Media keys ---------------------------------------------------------------
; Remove the leading "~" prefix if you want Kikite to exclusively capture media keys.
~Media_Play_Pause::SendKikiteControl("togglePlayPause")
~Media_Next::SendKikiteControl("next")
~Media_Prev::SendKikiteControl("previous")
~Media_Stop::SendKikiteControl("stop")

; --- Playback, volume & window shortcuts -------------------------------------
^!s::SendKikiteControl("toggleStar")                  ; Ctrl+Alt+S:     Favorite / un-favorite track
^!m::SendKikiteControl("toggleWindow")                ; Ctrl+Alt+M:     Show / hide Kikite window
^!Right::SendKikiteControl("seekRelative", "10000")   ; Ctrl+Alt+Right: Seek forward +10s
^!Left::SendKikiteControl("seekRelative", "-10000")   ; Ctrl+Alt+Left:  Seek backward -10s
^!Up::AdjustKikiteVolume(0.05)                        ; Ctrl+Alt+Up:    Volume +5%
^!Down::AdjustKikiteVolume(-0.05)                     ; Ctrl+Alt+Down:  Volume -5%
^!h::SendKikiteControl("shuffle")                     ; Ctrl+Alt+H:     Toggle shuffle
^!r::SendKikiteControl("repeat")                      ; Ctrl+Alt+R:     Cycle repeat (off / all / one)
