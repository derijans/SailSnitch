import QtQuick 2.0
import Sailfish.Silica 1.0

ListItem {
    id: ruleItem

    property string ruleName
    property string action
    property string duration
    property string destination
    property bool ruleEnabled
    property date expiresAt

    signal editRequested()

    contentHeight: Theme.itemSizeMedium
    onClicked: editRequested()

    menu: ContextMenu {
        MenuItem {
            text: qsTr("Edit")
            onClicked: ruleItem.editRequested()
        }
        MenuItem {
            text: qsTr("Delete")
            onClicked: {
                var name = ruleItem.ruleName
                ruleItem.remorseDelete(function() { backend.agent.deleteRule(name) })
            }
        }
    }

    Column {
        x: Theme.horizontalPageMargin
        width: parent.width - 2 * Theme.horizontalPageMargin
        anchors.verticalCenter: parent.verticalCenter

        Label {
            width: parent.width
            text: ruleItem.destination || qsTr("Any destination")
            color: ruleItem.highlighted ? Theme.highlightColor : Theme.primaryColor
            truncationMode: TruncationMode.Fade
        }
        Label {
            width: parent.width
            text: [backend.terms.actionText(ruleItem.action),
                   isNaN(ruleItem.expiresAt.getTime())
                       ? backend.terms.durationText(ruleItem.duration)
                       : qsTr("until %1").arg(Format.formatDate(ruleItem.expiresAt, Formatter.TimeValue)),
                   ruleItem.ruleEnabled ? "" : qsTr("Disabled")]
                  .filter(function(part) { return part !== "" }).join(" · ")
            font.pixelSize: Theme.fontSizeExtraSmall
            color: ruleItem.highlighted ? Theme.secondaryHighlightColor : Theme.secondaryColor
            truncationMode: TruncationMode.Fade
        }
    }
}
