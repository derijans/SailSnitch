import QtQuick 2.0
import Sailfish.Silica 1.0
import "../components"

Page {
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
        }

        section.property: "appName"
        section.delegate: SectionHeader {
            text: section || qsTr("Any app")
        }

        PullDownMenu {
            MenuItem {
                text: qsTr("Settings")
                onClicked: pageStack.push(Qt.resolvedUrl("SettingsPage.qml"))
            }
            MenuItem {
                text: qsTr("Connections")
                onClicked: pageStack.push(Qt.resolvedUrl("ConnectionsPage.qml"))
            }
            MenuItem {
                visible: backend.questions.hasQuestion
                text: qsTr("Open question")
                onClicked: backend.agent.questionDetails(backend.questions.current.token)
            }
        }

        delegate: RuleDelegate {
            ruleName: model.name
            action: model.action
            duration: model.duration
            destination: model.destination
            ruleEnabled: model.enabled
            expiresAt: model.expiresAt
            onEditRequested: pageStack.push(Qt.resolvedUrl("RuleEditDialog.qml"), {
                                                ruleName: model.name,
                                                appName: model.appName
                                            })
        }

        ViewPlaceholder {
            enabled: ruleList.count === 0
            text: backend.rules.searchText === "" ? qsTr("No rules") : qsTr("No matching rules")
        }

        VerticalScrollDecorator {}
    }

    Component.onCompleted: backend.agent.listRules()
}
