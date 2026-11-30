#pragma once

#include <QString>

class QIODevice;

struct DesktopEntry {
    QString name;
    QString icon;

    static DesktopEntry read(QIODevice &desktopFile);
};
