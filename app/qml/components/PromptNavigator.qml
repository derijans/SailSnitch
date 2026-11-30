import QtQuick 2.0
import Sailfish.Silica 1.0

Item {
    id: navigator

    property Page promptPage: null
    property bool promptWanted: false

    function update() {
        if (pageStack.busy) {
            return
        }
        if (!backend.questions.hasQuestion) {
            promptWanted = false
            closePrompt()
        } else if (promptWanted) {
            promptWanted = false
            openPrompt()
        }
    }

    function openPrompt() {
        if (promptPage === null) {
            promptPage = pageStack.push(Qt.resolvedUrl("../pages/PromptPage.qml"))
        } else if (pageStack.currentPage !== promptPage) {
            pageStack.pop(promptPage)
        }
    }

    function closePrompt() {
        if (promptPage !== null) {
            pageStack.pop(pageStack.previousPage(promptPage))
            promptPage = null
        }
    }

    Connections {
        target: backend.questions
        onPresentRequested: {
            navigator.promptWanted = true
            navigator.update()
        }
        onCurrentChanged: navigator.update()
    }

    Connections {
        target: pageStack
        onBusyChanged: navigator.update()
    }
}
