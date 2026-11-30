#include "desktopentry.h"

#include <QIODevice>
#include <QTextStream>

namespace {

const QString desktopEntryGroup = QStringLiteral("[Desktop Entry]");
const QString nameKeyPrefix = QStringLiteral("Name=");

bool isGroupHeader(const QString &line)
{
    return line.startsWith(QLatin1Char('['));
}

}

std::optional<QString> DesktopEntry::readName(QIODevice &desktopFile)
{
    QTextStream lines(&desktopFile);
    lines.setCodec("UTF-8");
    bool inDesktopEntry = false;
    while (!lines.atEnd()) {
        const QString line = lines.readLine().trimmed();
        if (isGroupHeader(line)) {
            inDesktopEntry = line == desktopEntryGroup;
            continue;
        }
        if (inDesktopEntry && line.startsWith(nameKeyPrefix)) {
            QString name = line.mid(nameKeyPrefix.size()).trimmed();
            if (!name.isEmpty()) {
                return name;
            }
        }
    }
    return std::nullopt;
}
