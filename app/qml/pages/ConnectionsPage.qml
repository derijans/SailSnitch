import QtQuick 2.0
import Sailfish.Silica 1.0

Page {
    SilicaListView {
        id: connectionList

        anchors.fill: parent
        model: backend.connections

        header: PageHeader {
            title: qsTr("Recent connections")
        }

        PullDownMenu {
            MenuItem {
                text: qsTr("Refresh")
                onClicked: backend.agent.recentConnections()
            }
        }

        delegate: ListItem {
            contentHeight: Theme.itemSizeMedium

            Column {
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                anchors.verticalCenter: parent.verticalCenter

                Label {
                    width: parent.width
                    text: model.appVerified ? model.appName : qsTr("%1 (unverified)").arg(model.appName)
                    truncationMode: TruncationMode.Fade
                }
                Label {
                    width: parent.width
                    text: [Format.formatDate(model.time, Formatter.TimeValue),
                           model.protocol,
                           model.destination + ":" + model.destinationPort,
                           model.ruleAction].join(" · ")
                    font.pixelSize: Theme.fontSizeExtraSmall
                    color: Theme.secondaryColor
                    truncationMode: TruncationMode.Fade
                }
            }
        }

        ViewPlaceholder {
            enabled: connectionList.count === 0
            text: qsTr("No connections yet")
        }

        VerticalScrollDecorator {}
    }

    Component.onCompleted: backend.agent.recentConnections()
}
