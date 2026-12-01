import QtQuick 2.0
import Sailfish.Silica 1.0

Slider {
    id: slider

    property int savedSeconds

    signal secondsChosen(int seconds)

    function showSavedSeconds() {
        value = savedSeconds
    }

    width: parent.width
    value: savedSeconds
    valueText: sliderValue === 0 ? qsTr("Off") : qsTr("%n s", "", sliderValue)
    onSavedSecondsChanged: showSavedSeconds()
    onDownChanged: {
        if (!down) {
            secondsChosen(sliderValue)
        }
    }
}
