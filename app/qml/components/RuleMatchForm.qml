import QtQuick 2.0
import Sailfish.Silica 1.0

Column {
    id: form

    property var editor

    width: parent.width

    TextField {
        width: parent.width
        label: qsTr("Host, empty for any")
        placeholderText: qsTr("Any host")
        inputMethodHints: Qt.ImhNoAutoUppercase | Qt.ImhNoPredictiveText | Qt.ImhUrlCharactersOnly
        text: form.editor.host
        onTextChanged: form.editor.host = text
    }
    TextField {
        width: parent.width
        label: qsTr("IP address or network, empty for any")
        placeholderText: qsTr("Any IP address")
        inputMethodHints: Qt.ImhNoAutoUppercase | Qt.ImhNoPredictiveText
        text: form.editor.address
        onTextChanged: form.editor.address = text
    }
    TextField {
        width: parent.width
        label: qsTr("Port, empty for any")
        placeholderText: qsTr("Any port")
        inputMethodHints: Qt.ImhDigitsOnly
        text: form.editor.port
        onTextChanged: form.editor.port = text
    }
    ChoiceComboBox {
        label: qsTr("Protocol")
        choices: backend.terms.protocols
        selectedKey: form.editor.protocol
        onKeyChosen: form.editor.protocol = key
    }
}
