import QtQuick 2.0
import Sailfish.Silica 1.0

Row {
    id: heading

    property string iconSource
    property string name
    property bool verified

    readonly property string defaultIconSource: "image://theme/icon-launcher-default"

    x: Theme.horizontalPageMargin
    width: parent.width - 2 * Theme.horizontalPageMargin
    spacing: Theme.paddingLarge

    Image {
        id: icon

        width: Theme.iconSizeLauncher
        height: Theme.iconSizeLauncher
        sourceSize.width: width
        sourceSize.height: height
        source: heading.iconSource !== "" ? heading.iconSource : heading.defaultIconSource
        onStatusChanged: {
            if (status === Image.Error) {
                source = heading.defaultIconSource
            }
        }
    }

    Column {
        width: parent.width - icon.width - parent.spacing
        anchors.verticalCenter: parent.verticalCenter

        Label {
            width: parent.width
            text: heading.name
            font.pixelSize: Theme.fontSizeLarge
            color: Theme.highlightColor
            truncationMode: TruncationMode.Fade
        }
        Label {
            width: parent.width
            visible: !heading.verified
            text: qsTr("Identity not verified")
            font.pixelSize: Theme.fontSizeSmall
            color: Theme.secondaryHighlightColor
            wrapMode: Text.Wrap
        }
    }
}
