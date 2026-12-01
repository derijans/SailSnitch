import QtQuick 2.0
import Sailfish.Silica 1.0
import "../components"

Page {
    id: page

    readonly property QtObject prompt: backend.promptSettings
    readonly property QtObject daemon: backend.daemonSettings
    readonly property bool daemonChangeable: daemon.connected && daemon.known

    function showSavedSettings() {
        timeoutSlider.showSavedSeconds()
        quietPeriodSlider.showSavedSeconds()
        actionBox.showSelectedKey()
        durationBox.showSelectedKey()
        targetBox.showSelectedKey()
        withoutAgentBox.showSelectedKey()
        logLevelBox.showSelectedKey()
    }

    Connections {
        target: page.prompt
        onChanged: page.showSavedSettings()
    }

    Connections {
        target: page.daemon
        onChanged: page.showSavedSettings()
    }

    RemorsePopup {
        id: firewallOffRemorse
    }

    SilicaFlickable {
        anchors.fill: parent
        contentHeight: column.height + Theme.paddingLarge

        VerticalScrollDecorator {}

        PullDownMenu {
            MenuItem {
                text: qsTr("Setup and firewall backup")
                onClicked: pageStack.push(Qt.resolvedUrl("SetupPage.qml"))
            }
        }

        Column {
            id: column

            width: parent.width

            PageHeader {
                title: qsTr("Settings")
            }

            SectionHeader {
                text: qsTr("Firewall")
            }

            TextSwitch {
                text: qsTr("Firewall on")
                description: page.daemonChangeable
                             ? qsTr("When off, every connection passes without a question, also after a restart.")
                             : qsTr("The firewall service is not connected.")
                enabled: page.daemonChangeable
                automaticCheck: false
                checked: page.daemon.intercepting
                onClicked: {
                    if (checked) {
                        firewallOffRemorse.execute(qsTr("Switching the firewall off"),
                                                   function() { page.daemon.setIntercepting(false) })
                    } else {
                        page.daemon.setIntercepting(true)
                    }
                }
            }

            SectionHeader {
                text: qsTr("Prompt")
            }

            SecondsSlider {
                id: timeoutSlider

                enabled: page.prompt.loaded
                label: qsTr("Time to answer")
                minimumValue: page.prompt.timeoutMinSeconds
                maximumValue: Math.max(page.prompt.timeoutMaxSeconds, minimumValue + stepSize)
                stepSize: 1
                savedSeconds: page.prompt.timeoutSeconds
                onSecondsChosen: page.prompt.setTimeoutSeconds(seconds)
            }

            SecondsSlider {
                id: quietPeriodSlider

                enabled: page.prompt.loaded
                label: qsTr("No new prompt after an unanswered one")
                minimumValue: 0
                maximumValue: Math.max(page.prompt.quietPeriodMaxSeconds, stepSize)
                stepSize: 10
                savedSeconds: page.prompt.quietPeriodSeconds
                onSecondsChosen: page.prompt.setQuietPeriodSeconds(seconds)
            }

            SectionHeader {
                text: qsTr("Prompt defaults")
            }

            Label {
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                wrapMode: Text.Wrap
                font.pixelSize: Theme.fontSizeSmall
                color: Theme.secondaryHighlightColor
                text: qsTr("The prompt starts with these choices. A prompt nobody answers in time gets them too.")
            }

            ChoiceComboBox {
                id: actionBox

                enabled: page.prompt.loaded
                label: qsTr("Action")
                choices: backend.terms.ruleActions
                selectedKey: page.prompt.action
                onKeyChosen: page.prompt.setAction(key)
            }

            ChoiceComboBox {
                id: durationBox

                enabled: page.prompt.loaded
                label: qsTr("Duration")
                choices: backend.terms.answerDurations
                selectedKey: page.prompt.duration
                onKeyChosen: page.prompt.setDuration(key)
            }

            ChoiceComboBox {
                id: targetBox

                enabled: page.prompt.loaded
                label: qsTr("Apply to")
                choices: backend.settingTerms.defaultTargets
                selectedKey: page.prompt.target
                onKeyChosen: page.prompt.setTarget(key)
            }

            Label {
                visible: page.prompt.target !== "app"
                x: Theme.horizontalPageMargin
                width: parent.width - 2 * Theme.horizontalPageMargin
                wrapMode: Text.Wrap
                font.pixelSize: Theme.fontSizeSmall
                color: Theme.errorColor
                text: qsTr("Rules made with this default apply to all apps.")
            }

            SectionHeader {
                text: qsTr("Also match")
            }

            Repeater {
                model: backend.settingTerms.defaultFields

                TextSwitch {
                    text: modelData.text
                    enabled: page.prompt.loaded && modelData.key !== page.prompt.target
                    automaticCheck: false
                    checked: page.prompt.alsoMatch.indexOf(modelData.key) >= 0
                    onClicked: page.prompt.setFieldChecked(modelData.key, !checked)
                }
            }

            SectionHeader {
                text: qsTr("Firewall service")
            }

            ChoiceComboBox {
                id: withoutAgentBox

                enabled: page.daemonChangeable
                label: qsTr("Action while SailSnitch is not running")
                description: qsTr("Applies before login and when the agent stops.")
                choices: backend.terms.ruleActions
                selectedKey: page.daemon.defaultAction
                onKeyChosen: page.daemon.setDefaultAction(key)
            }

            ChoiceComboBox {
                id: logLevelBox

                enabled: page.daemonChangeable
                label: qsTr("Log level")
                choices: backend.settingTerms.logLevels
                selectedKey: page.daemon.logLevel
                onKeyChosen: page.daemon.setLogLevel(key)
            }
        }
    }
}
