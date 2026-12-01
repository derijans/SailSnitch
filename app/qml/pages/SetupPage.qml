import QtQuick 2.0
import Sailfish.Silica 1.0
import "../components"

Page {
    id: page

    readonly property QtObject backup: backend.firewallBackup
    readonly property QtObject daemon: backend.daemonSettings
    readonly property bool restartNeeded: backup.restartNeeded

    onStatusChanged: {
        if (status === PageStatus.Active) {
            backup.refresh()
        }
    }

    Connections {
        target: page.daemon
        onChanged: {
            if (page.status === PageStatus.Active) {
                page.backup.refresh()
            }
        }
    }

    RemorsePopup {
        id: restoreRemorse
    }

    SilicaFlickable {
        anchors.fill: parent
        contentHeight: column.height + Theme.paddingLarge

        VerticalScrollDecorator {}

        Column {
            id: column

            width: parent.width
            spacing: Theme.paddingMedium

            PageHeader {
                title: qsTr("Setup")
            }

            Column {
                width: parent.width
                visible: page.restartNeeded
                spacing: Theme.paddingMedium

                SectionHeader {
                    text: qsTr("Restart needed")
                }

                InfoLabel {
                    text: qsTr("SailSnitch needs one phone restart after the first install, so that its parts can talk to each other. Restart the phone, then open SailSnitch again.")
                }

                Button {
                    anchors.horizontalCenter: parent.horizontalCenter
                    text: qsTr("Check again")
                    onClicked: page.backup.refresh()
                }
            }

            SectionHeader {
                text: qsTr("How SailSnitch works")
            }

            InfoLabel {
                text: qsTr("When an app connects to the network and no rule covers it, SailSnitch asks you. Answer in the notification, or tap it for all choices.")
            }

            InfoLabel {
                text: qsTr("Your answers become rules. The Rules page lists them, and Settings holds the prompt defaults and the firewall switch.")
            }

            FirewallBackupSection {
                visible: !page.restartNeeded
                onRestoreWanted: restoreRemorse.execute(qsTr("Restoring the backup"),
                                                        function() { page.backup.restoreBackup() })
            }

            SectionHeader {
                text: qsTr("Firewall")
            }

            InfoLabel {
                text: page.daemon.intercepting
                      ? qsTr("The firewall is on.")
                      : qsTr("The firewall is off. Every connection passes without a question until you turn it on.")
            }

            Button {
                anchors.horizontalCenter: parent.horizontalCenter
                visible: !page.daemon.intercepting
                enabled: page.daemon.connected && page.daemon.known && !page.restartNeeded
                text: qsTr("Turn the firewall on")
                onClicked: page.daemon.setIntercepting(true)
            }

            Button {
                anchors.horizontalCenter: parent.horizontalCenter
                text: qsTr("Done")
                onClicked: {
                    backend.setup.markCompleted()
                    pageStack.pop()
                }
            }
        }
    }
}
