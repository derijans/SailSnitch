import QtQuick 2.0
import Sailfish.Silica 1.0

Column {
    id: section

    readonly property QtObject backup: backend.firewallBackup
    readonly property bool ready: backup.ready

    signal restoreWanted()

    width: parent.width

    SectionHeader {
        text: qsTr("Firewall backup")
    }

    InfoLabel {
        text: section.backup.hasBackup
              ? qsTr("Saved at install on %1, Sailfish OS %2.")
                .arg(Qt.formatDateTime(section.backup.backupSavedAt, Qt.DefaultLocaleShortDate))
                .arg(section.backup.backupOsVersion)
              : qsTr("There is no backup. It is saved only at the first install.")
        visible: section.ready
    }

    InfoLabel {
        visible: section.ready && section.backup.sailSnitchEntries > 0
        text: qsTr("SailSnitch has %n rules or chains in the firewall.", "", section.backup.sailSnitchEntries)
    }

    InfoLabel {
        visible: section.ready && section.backup.matchesBackup
        text: qsTr("The firewall matches the backup.")
    }

    InfoLabel {
        visible: section.ready && section.backup.hasBackup && !section.backup.matchesBackup
        text: qsTr("Differences to the backup. ConnMan changes its own chains when the network changes.")
    }

    Repeater {
        model: section.ready ? section.backup.differences : null

        DetailItem {
            label: model.location
            value: model.description
        }
    }

    InfoLabel {
        visible: section.backup.problem.length > 0
        color: Theme.errorColor
        text: section.backup.problem
    }

    BusyIndicator {
        anchors.horizontalCenter: parent.horizontalCenter
        size: BusyIndicatorSize.Medium
        running: section.backup.busy
        visible: running
    }

    Button {
        anchors.horizontalCenter: parent.horizontalCenter
        visible: section.ready
        enabled: !section.backup.busy
        text: qsTr("Remove SailSnitch from the firewall")
        onClicked: section.backup.removeSailSnitch()
    }

    InfoLabel {
        visible: section.ready
        color: Theme.secondaryHighlightColor
        text: qsTr("Turns the firewall off and removes every SailSnitch rule. Your SailSnitch rules stay saved.")
    }

    Button {
        anchors.horizontalCenter: parent.horizontalCenter
        visible: section.ready && section.backup.hasBackup
        enabled: section.backup.canRestore
        text: qsTr("Restore the backup")
        onClicked: section.restoreWanted()
    }

    InfoLabel {
        visible: section.ready && section.backup.hasBackup
        color: Theme.secondaryHighlightColor
        text: qsTr("Remove SailSnitch first. Restoring replaces the firewall with the backup and restarts ConnMan, so the network drops for a moment.")
    }

    InfoLabel {
        visible: section.ready && section.backup.hasBackup
        color: Theme.errorColor
        text: qsTr("An active VPN or tethering may disconnect and need to be reconnected.")
    }
}
