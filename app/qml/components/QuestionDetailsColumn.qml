import QtQuick 2.0
import Sailfish.Silica 1.0

Column {
    id: details

    property var question

    width: parent.width

    DetailItem {
        label: qsTr("Host")
        value: details.question.destinationHost || qsTr("Unknown")
    }
    DetailItem {
        label: qsTr("IP address")
        value: details.question.destinationIp || ""
    }
    DetailItem {
        label: qsTr("Port")
        value: details.question.destinationPort || ""
    }
    DetailItem {
        label: qsTr("Protocol")
        value: details.question.protocol || ""
    }
    DetailItem {
        visible: value !== ""
        label: qsTr("Program")
        value: details.question.processPath || ""
    }
    DetailItem {
        visible: value !== ""
        label: qsTr("Command line (unverified)")
        value: details.question.commandLine || ""
    }
    DetailItem {
        label: qsTr("Process id")
        value: details.question.processId || ""
    }
    DetailItem {
        label: qsTr("User id")
        value: details.question.userId !== undefined ? details.question.userId : ""
    }
    DetailItem {
        label: qsTr("Identity")
        value: details.question.appIdentity || ""
    }
}
