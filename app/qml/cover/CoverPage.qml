import QtQuick 2.0
import Sailfish.Silica 1.0

CoverBackground {
    CoverPlaceholder {
        text: backend.questions.hasQuestion ? qsTr("Connection request waiting") : qsTr("SailSnitch")
    }
}
