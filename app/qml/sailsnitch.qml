import QtQuick 2.0
import Sailfish.Silica 1.0
import "pages"
import "components"

ApplicationWindow {
    initialPage: Component { RulesPage {} }
    cover: Qt.resolvedUrl("cover/CoverPage.qml")
    allowedOrientations: defaultAllowedOrientations

    Component.onCompleted: {
        if (!backend.setup.completed) {
            pageStack.push(Qt.resolvedUrl("pages/SetupPage.qml"), {}, PageStackAction.Immediate)
        }
    }

    PromptNavigator {}
    ErrorNotice {}
}
