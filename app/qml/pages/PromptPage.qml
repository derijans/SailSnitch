import QtQuick 2.0
import Sailfish.Silica 1.0
import "../components"

Page {
    id: page

    readonly property var question: backend.questions.current
    readonly property var choices: backend.prompt
    property string answeredToken
    readonly property int millisecondsPerSecond: 1000
    property double now: Date.now()
    readonly property int secondsLeft: question.deadline ? secondsUntil(question.deadline) : 0

    function secondsUntil(deadline) {
        return Math.max(0, Math.round((deadline.getTime() - now) / millisecondsPerSecond))
    }

    function answer(action) {
        choices.action = action
        if (choices.needsConfirmation) {
            confirmation.execute(qsTr("Allowing every app, always"), sendAnswer)
        } else {
            sendAnswer()
        }
    }

    function sendAnswer() {
        answeredToken = question.token
        choices.answer()
    }

    RemorsePopup {
        id: confirmation
    }

    SilicaFlickable {
        anchors.fill: parent
        contentHeight: content.height + Theme.paddingLarge

        Column {
            id: content

            width: parent.width
            spacing: Theme.paddingMedium

            PageHeader {
                title: qsTr("Connection request")
                description: backend.questions.waitingCount > 0
                             ? qsTr("Default action in %1 s, %2 more waiting").arg(page.secondsLeft)
                                   .arg(backend.questions.waitingCount)
                             : qsTr("Default action in %1 s").arg(page.secondsLeft)
            }

            AppHeading {
                iconSource: page.question.appIcon || ""
                name: page.question.appName || ""
                verified: page.question.appVerified === true
            }

            Label {
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                text: qsTr("%1 is connecting to %2 on %3 port %4")
                      .arg(page.question.appName || "")
                      .arg(page.question.destinationHost || page.question.destinationIp || "")
                      .arg((page.question.protocol || "").toUpperCase())
                      .arg(page.question.destinationPort || "")
                color: Theme.highlightColor
                wrapMode: Text.Wrap
            }

            ButtonLayout {
                Repeater {
                    model: page.choices.actions

                    Button {
                        text: modelData.text
                        enabled: page.question.token !== page.answeredToken
                        onClicked: page.answer(modelData.key)
                    }
                }
            }

            ChoiceComboBox {
                label: qsTr("Duration")
                choices: page.choices.durations
                selectedKey: page.choices.duration
                onKeyChosen: page.choices.duration = key
            }

            ComboBox {
                id: targetChoice

                label: qsTr("Apply to")
                currentIndex: page.choices.targetIndex

                menu: ContextMenu {
                    Repeater {
                        model: page.choices.targets

                        MenuItem {
                            text: modelData.text
                            onClicked: page.choices.targetIndex = index
                        }
                    }
                }
            }

            Label {
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                visible: page.choices.coversAllApps
                text: qsTr("This rule applies to all apps.")
                color: Theme.errorColor
                wrapMode: Text.Wrap
            }

            SectionHeader {
                text: qsTr("Also match")
            }

            Repeater {
                model: page.choices.fields

                TextSwitch {
                    text: modelData.text
                    enabled: modelData.enabled
                    automaticCheck: false
                    checked: page.choices.checkedFields.indexOf(modelData.key) >= 0
                    onClicked: page.choices.setFieldChecked(modelData.key, !checked)
                }
            }

            SectionHeader {
                text: qsTr("Details")
            }

            QuestionDetailsColumn {
                question: page.question
            }
        }

        VerticalScrollDecorator {}
    }

    Timer {
        interval: page.millisecondsPerSecond
        repeat: true
        running: page.status === PageStatus.Active && page.secondsLeft > 0
        onTriggered: page.now = Date.now()
    }

    Connections {
        target: backend.agent
        onErrorOccurred: page.answeredToken = ""
    }

    Connections {
        target: page.choices
        onChanged: targetChoice.currentIndex = page.choices.targetIndex
    }
}
