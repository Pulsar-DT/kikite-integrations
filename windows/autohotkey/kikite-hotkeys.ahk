#Requires AutoHotkey v2.0
; Global hotkeys for Kikite Desktop IPC v1 (Windows)
; Auto-discovers %LOCALAPPDATA%\kikite\ipc.json with fallback to http://127.0.0.1:47823.

GetKikiteIpcUrl() {
    envUrl := EnvGet("KIKITE_IPC_URL")
    if (envUrl != "")
        return RTrim(envUrl, "/")

    localAppData := EnvGet("LOCALAPPDATA")
    if (localAppData != "") {
        discFile := localAppData "\kikite\ipc.json"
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

SendKikiteControl(action, valueJson := "") {
    url := GetKikiteIpcUrl() "/control"
    body := valueJson != ""
        ? '{"action":"' action '","value":' valueJson '}'
        : '{"action":"' action '"}'

    try {
        http := ComObject("WinHttp.WinHttpRequest.5.1")
        http.SetTimeouts(1000, 1000, 1500, 1500)
        http.Open("POST", url, false)
        http.SetRequestHeader("Content-Type", "application/json")
        http.Send(body)
    } catch {
        ; Kikite is not running; ignore silently.
    }
}

; Media keys (remove "~" if you want Kikite to exclusively capture them)
~Media_Play_Pause::SendKikiteControl("togglePlayPause")
~Media_Next::SendKikiteControl("next")
~Media_Prev::SendKikiteControl("previous")

; Extra shortcuts
^!s::SendKikiteControl("toggleStar")       ; Ctrl+Alt+S: Favorite / un-favorite track
^!m::SendKikiteControl("toggleWindow")     ; Ctrl+Alt+M: Show / hide Kikite window
^!Right::SendKikiteControl("seekRelative", "10000")   ; Ctrl+Alt+Right: +10s
^!Left::SendKikiteControl("seekRelative", "-10000")   ; Ctrl+Alt+Left:  -10s
