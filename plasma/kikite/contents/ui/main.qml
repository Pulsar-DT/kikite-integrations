import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import org.kde.plasma.plasmoid
import org.kde.plasma.core as PlasmaCore

PlasmoidItem {
    id: root
    preferredRepresentation: fullRepresentation
    Plasmoid.icon: "audio-x-generic"

    property string ipcUrl: "http://127.0.0.1:47823"
    property var state: null

    onStateChanged: {
        if (state && state.playing) {
            plasmoid.status = PlasmaCore.Types.ActiveStatus;
        } else {
            plasmoid.status = PlasmaCore.Types.PassiveStatus;
        }
    }

    Component.onCompleted: {
        pollTimer.start();
    }

    Timer {
        id: pollTimer
        interval: 1000
        repeat: true
        running: false
        onTriggered: fetchState()
    }

    function fetchState() {
        var xhr = new XMLHttpRequest();
        xhr.open("GET", ipcUrl + "/state", false);
        xhr.send();
        if (xhr.status === 200) {
            try {
                state = JSON.parse(xhr.responseText);
            } catch (e) {
                console.log("JSON parse error:", e);
            }
        }
    }

    fullRepresentation: ColumnLayout {
        spacing: units.smallSpacing
        Layout.minimumWidth: 280
        Layout.maximumWidth: 320

        Text {
            text: state ? state.track?.title || "No track" : "Loading..."
            font.pointSize: 11
            elide: Text.ElideRight
            Layout.fillWidth: true
        }

        Text {
            text: state ? state.track?.artist || "" : ""
            font.pointSize: 9
            color: theme.palette.normal.midgroundText
            elide: Text.ElideRight
            Layout.fillWidth: true
        }

        RowLayout {
            spacing: units.smallSpacing
            Layout.alignment: Qt.AlignHCenter

            Button {
                text: "⏮"
                onClicked: sendControl("previous")
            }
            Button {
                text: state?.playing ? "⏸" : "▶"
                onClicked: sendControl("togglePlayPause")
            }
            Button {
                text: "⏭"
                onClicked: sendControl("next")
            }
        }

        ProgressBar {
            value: state ? (state.positionMs / state.durationMs) : 0
            Layout.fillWidth: true
        }
    }

    function sendControl(action) {
        var xhr = new XMLHttpRequest();
        xhr.open("POST", ipcUrl + "/control");
        xhr.setRequestHeader("Content-Type", "application/json");
        xhr.send(JSON.stringify({action: action}));
    }
}