import QtQuick 2.0
import Sailfish.Silica 1.0

Column {
    id: tree

    property string summary

    x: Theme.horizontalPageMargin
    width: parent.width - 2 * Theme.horizontalPageMargin
    spacing: Theme.paddingSmall

    Label {
        width: parent.width
        text: qsTr("This rule matches more than the form can show. It keeps these conditions:")
        color: Theme.secondaryHighlightColor
        font.pixelSize: Theme.fontSizeSmall
        wrapMode: Text.Wrap
    }
    Label {
        width: parent.width
        text: tree.summary
        color: Theme.highlightColor
        font.pixelSize: Theme.fontSizeSmall
        wrapMode: Text.WrapAnywhere
    }
}
