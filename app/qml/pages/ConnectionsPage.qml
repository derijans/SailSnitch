import QtQuick 2.0
import Sailfish.Silica 1.0
import "../components"

Page {
    id: page

    readonly property int refreshIntervalMs: 3000

    SilicaListView {
        id: connectionList

        anchors.fill: parent
        model: backend.connections

        header: PageHeader {
            title: qsTr("Connections")
        }

        delegate: ConnectionDelegate {
            appName: model.appName
            appVerified: model.appVerified
            time: model.time
            protocol: model.protocol
            destination: model.destination
            destinationPort: model.destinationPort
            ruleAction: model.ruleAction
        }

        ViewPlaceholder {
            enabled: connectionList.count === 0
            text: qsTr("No connections yet")
        }

        VerticalScrollDecorator {}
    }

    Timer {
        interval: page.refreshIntervalMs
        repeat: true
        triggeredOnStart: true
        running: page.status === PageStatus.Active && Qt.application.state === Qt.ApplicationActive
        onTriggered: backend.agent.recentConnections()
    }
}
