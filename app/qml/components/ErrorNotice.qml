import QtQuick 2.0
import Sailfish.Silica 1.0

Item {
    Notice {
        id: notice

        duration: Notice.Long
    }

    Connections {
        target: backend.agent
        onErrorOccurred: {
            notice.text = message
            notice.show()
        }
    }
}
