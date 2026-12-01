import QtQuick 2.0
import Sailfish.Silica 1.0

ComboBox {
    id: comboBox

    property var choices: []
    property string selectedKey

    signal keyChosen(string key)

    function indexOfKey(key) {
        for (var index = 0; index < choices.length; ++index) {
            if (choices[index].key === key) {
                return index
            }
        }
        return -1
    }

    function showSelectedKey() {
        currentIndex = indexOfKey(selectedKey)
    }

    currentIndex: indexOfKey(selectedKey)
    onSelectedKeyChanged: showSelectedKey()
    onChoicesChanged: showSelectedKey()

    menu: ContextMenu {
        Repeater {
            model: comboBox.choices

            MenuItem {
                text: modelData.text
                enabled: modelData.enabled !== false
                onClicked: comboBox.keyChosen(modelData.key)
            }
        }
    }
}
