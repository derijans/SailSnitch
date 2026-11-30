#include "desktopentry.h"

#include <QIODevice>
#include <QTextStream>

namespace {

const QString desktopEntryGroup = QStringLiteral("[Desktop Entry]");
const QString nameKeyPrefix = QStringLiteral("Name=");
const QString iconKeyPrefix = QStringLiteral("Icon=");

bool isGroupHeader(const QString &line)
{
    return line.startsWith(QLatin1Char('['));
}

void readFirstValue(const QString &line, const QString &keyPrefix, QString &value)
{
    if (value.isEmpty() && line.startsWith(keyPrefix)) {
        value = line.mid(keyPrefix.size()).trimmed();
    }
}

}

DesktopEntry DesktopEntry::read(QIODevice &desktopFile)
{
    QTextStream lines(&desktopFile);
    lines.setCodec("UTF-8");
    DesktopEntry entry;
    bool inDesktopEntry = false;
    while (!lines.atEnd()) {
        const QString line = lines.readLine().trimmed();
        if (isGroupHeader(line)) {
            inDesktopEntry = line == desktopEntryGroup;
        } else if (inDesktopEntry) {
            readFirstValue(line, nameKeyPrefix, entry.name);
            readFirstValue(line, iconKeyPrefix, entry.icon);
        }
    }
    return entry;
}
