#include "applicationsdirectory.h"

#include "filenames.h"

#include <QDir>
#include <QFile>

#include <utility>

namespace {

const QString desktopFileSuffix = QStringLiteral(".desktop");

}

ApplicationsDirectory::ApplicationsDirectory(QString path)
    : m_path(std::move(path))
{
}

std::optional<DesktopEntry> ApplicationsDirectory::entry(const QString &desktopId) const
{
    if (!FileNames::isPlainFileName(desktopId)) {
        return std::nullopt;
    }
    QFile desktopFile(QDir(m_path).filePath(desktopId + desktopFileSuffix));
    if (!desktopFile.open(QIODevice::ReadOnly | QIODevice::Text)) {
        return std::nullopt;
    }
    return DesktopEntry::read(desktopFile);
}
