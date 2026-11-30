import QtQuick 2.0
import Sailfish.Silica 1.0

Page {
    id: page

    property string statusText

    SilicaListView {
        id: ruleList

        anchors.fill: parent
        model: backend.rules

        header: Column {
            width: ruleList.width

            PageHeader {
                title: qsTr("Rules")
            }
            SearchField {
                width: parent.width
                placeholderText: qsTr("Search rules")
                onTextChanged: backend.rules.searchText = text
            }
            Label {
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                visible: page.statusText !== ""
                text: page.statusText
                wrapMode: Text.Wrap
                color: Theme.highlightColor
            }
        }

        PullDownMenu {
            MenuItem {
                text: qsTr("Recent connections")
                onClicked: pageStack.push(Qt.resolvedUrl("ConnectionsPage.qml"))
            }
            MenuItem {
                text: qsTr("Reload rules")
                onClicked: backend.agent.listRules()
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
                    text: model.name
                    truncationMode: TruncationMode.Fade
                }
                Label {
                    width: parent.width
                    text: [model.action, model.appName || qsTr("any app"), model.destination || qsTr("any destination")].join(" · ")
                    font.pixelSize: Theme.fontSizeExtraSmall
                    color: Theme.secondaryColor
                    truncationMode: TruncationMode.Fade
                }
            }
        }

        ViewPlaceholder {
            enabled: ruleList.count === 0
            text: qsTr("No rules")
        }

        VerticalScrollDecorator {}
    }

    Connections {
        target: backend.agent
        onErrorOccurred: page.statusText = message
        onQuestionReceived: page.statusText = qsTr("Question: %1 to %2 port %3")
            .arg(connection.appIdentity)
            .arg(connection.destinationHost || connection.destinationIp)
            .arg(connection.destinationPort)
    }

    Component.onCompleted: backend.agent.listRules()
}
