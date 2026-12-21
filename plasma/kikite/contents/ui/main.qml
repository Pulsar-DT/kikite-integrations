import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import org.kde.plasma.plasmoid
import org.kde.plasma.core as PlasmaCore

PlasmoidItem {
    id: root
    preferredRepresentation: fullRepresentation
    Plasmoid.icon: state?.playing ? "media-playback-start" : "media-playback-pause"

    property string ipcUrl: "http://127.0.0.1:47823"
    property var state: null
    property real progress: state && state.durationMs > 0 ? state.positionMs / state.durationMs : 0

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
        spacing: units.smallSpacing * 2
        Layout.minimumWidth: 320
        Layout.maximumWidth: 360

        RowLayout {
            spacing: units.largeSpacing
            Layout.fillWidth: true

            Image {
                source: state?.track?.coverPath ? "file://" + state.track.coverPath : ""
                Layout.preferredWidth: 64
                Layout.preferredHeight: 64
                fillMode: Image.PreserveAspectCrop
                cache: false
                visible: status === Image.Ready
            }

            ColumnLayout {
                spacing: units.smallSpacing
                Layout.fillWidth: true

                Text {
                    text: state?.track?.title || "No track"
                    font.pointSize: theme.defaultFont.pointSize + 1
                    font.bold: true
                    elide: Text.ElideRight
                    Layout.fillWidth: true
                }

                Text {
                    text: state?.track?.artist || ""
                    font.pointSize: theme.defaultFont.pointSize - 1
                    color: theme.palette.normal.midgroundText
                    elide: Text.ElideRight
                    Layout.fillWidth: true
                }
            }
        }

        ProgressBar {
            id: progressBar
            value: progress
            Layout.fillWidth: true
            Layout.preferredHeight: units.smallSpacing * 2
        }

        RowLayout {
            spacing: units.smallSpacing
            Layout.alignment: Qt.AlignHCenter

            ToolButton {
                icon.name: "media-skip-backward"
                onClicked: sendControl("previous")
            }
            ToolButton {
                icon.name: state?.playing ? "media-playback-pause" : "media-playback-start"
                onClicked: sendControl("togglePlayPause")
            }
            ToolButton {
                icon.name: "media-skip-forward"
                onClicked: sendControl("next")
            }
        }
    }

    function sendControl(action) {
        var xhr = new XMLHttpRequest();
        xhr.open("POST", ipcUrl + "/control");
        xhr.setRequestHeader("Content-Type", "application/json");
        xhr.send(JSON.stringify({action: action}));
    }
}