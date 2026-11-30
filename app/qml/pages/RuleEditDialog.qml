import QtQuick 2.0
import Sailfish.Silica 1.0
import "../components"

Dialog {
    id: dialog

    property string ruleName
    property string appName
    property bool ruleFound

    readonly property var editor: backend.ruleEditor

    canAccept: ruleFound && editor.problem === ""

    RemorsePopup {
        id: deletion
    }

    SilicaFlickable {
        anchors.fill: parent
        contentHeight: content.height + Theme.paddingLarge

        PullDownMenu {
            visible: dialog.ruleFound

            MenuItem {
                text: qsTr("Delete")
                onClicked: deletion.execute(qsTr("Deleting rule"), function() {
                    dialog.editor.remove()
                    pageStack.pop()
                })
            }
        }

        Column {
            id: content

            width: parent.width

            DialogHeader {
                acceptText: qsTr("Save")
                title: dialog.editor.name
            }

            Label {
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                visible: !dialog.ruleFound
                text: qsTr("This rule no longer exists.")
                color: Theme.highlightColor
                wrapMode: Text.Wrap
            }

            Column {
                width: parent.width
                visible: dialog.ruleFound

                SectionHeader {
                    text: qsTr("App")
                }
                DetailItem {
                    label: qsTr("App")
                    value: dialog.appName || qsTr("Any app")
                }
                DetailItem {
                    visible: value !== ""
                    label: qsTr("Identity")
                    value: dialog.editor.appIdentity
                }
                DetailItem {
                    visible: value !== ""
                    label: qsTr("State")
                    value: dialog.editor.appState
                }

                SectionHeader {
                    text: qsTr("Decision")
                }
                ChoiceComboBox {
                    label: qsTr("Action")
                    choices: backend.terms.ruleActions
                    selectedKey: dialog.editor.action
                    onKeyChosen: dialog.editor.action = key
                }
                ChoiceComboBox {
                    label: qsTr("Duration")
                    choices: backend.terms.ruleDurations
                    selectedKey: dialog.editor.duration
                    onKeyChosen: dialog.editor.duration = key
                }
                TextSwitch {
                    text: qsTr("Enabled")
                    automaticCheck: false
                    checked: dialog.editor.enabled
                    onClicked: dialog.editor.enabled = !checked
                }
                TextSwitch {
                    text: qsTr("Priority rule")
                    description: qsTr("Checked before rules without priority")
                    automaticCheck: false
                    checked: dialog.editor.precedence
                    onClicked: dialog.editor.precedence = !checked
                }
                TextSwitch {
                    text: qsTr("Do not log")
                    description: qsTr("Matching connections stay out of the connection log")
                    automaticCheck: false
                    checked: dialog.editor.nolog
                    onClicked: dialog.editor.nolog = !checked
                }

                SectionHeader {
                    text: qsTr("Destination")
                }
                RuleMatchForm {
                    visible: dialog.editor.matchEditable
                    editor: dialog.editor
                }
                RuleTreeSummary {
                    visible: !dialog.editor.matchEditable
                    summary: dialog.editor.operatorSummary
                }

                Label {
                    x: Theme.horizontalPageMargin
                    width: parent.width - 2 * Theme.horizontalPageMargin
                    visible: text !== ""
                    text: dialog.editor.problem
                    color: Theme.errorColor
                    wrapMode: Text.Wrap
                }

                TextField {
                    width: parent.width
                    label: qsTr("Description")
                    placeholderText: qsTr("Description")
                    text: dialog.editor.description
                    onTextChanged: dialog.editor.description = text
                }
            }
        }

        VerticalScrollDecorator {}
    }

    Component.onCompleted: ruleFound = editor.load(ruleName)

    onAccepted: editor.save()
}
