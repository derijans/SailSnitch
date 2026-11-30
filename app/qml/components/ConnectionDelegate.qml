import QtQuick 2.0
import Sailfish.Silica 1.0

ListItem {
    id: connectionItem

    property string appName
    property bool appVerified
    property date time
    property string protocol
    property string destination
    property int destinationPort
    property string ruleAction

    contentHeight: Theme.itemSizeMedium

    Column {
        x: Theme.horizontalPageMargin
        width: parent.width - 2 * Theme.horizontalPageMargin
        anchors.verticalCenter: parent.verticalCenter

        Label {
            width: parent.width
            text: connectionItem.appVerified ? connectionItem.appName
                                             : qsTr("%1 (not verified)").arg(connectionItem.appName)
            truncationMode: TruncationMode.Fade
        }
        Label {
            width: parent.width
            text: [Format.formatDate(connectionItem.time, Formatter.TimeValue),
                   connectionItem.protocol,
                   connectionItem.destination + ":" + connectionItem.destinationPort,
                   backend.terms.actionText(connectionItem.ruleAction)].join(" · ")
            font.pixelSize: Theme.fontSizeExtraSmall
            color: Theme.secondaryColor
            truncationMode: TruncationMode.Fade
        }
    }
}
