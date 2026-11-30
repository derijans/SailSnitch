#include "appicons.h"

#include "appidentity.h"
#include "filenames.h"

#include <QDir>
#include <QFileInfo>
#include <QUrl>

#include <array>
#include <utility>

namespace {

const QString themeIconPrefix = QStringLiteral("icon-");
const QString themeImageProvider = QStringLiteral("image://theme/");
const QString iconFileSuffix = QStringLiteral(".png");
const std::array launcherIconSizesLargestFirst{
    QStringLiteral("172x172"),
    QStringLiteral("128x128"),
    QStringLiteral("108x108"),
    QStringLiteral("86x86"),
};

}

AppIcons::AppIcons(QString applicationsDir, QString iconThemeDir)
    : m_applications(std::move(applicationsDir))
    , m_iconThemeDir(std::move(iconThemeDir))
{
}

QString AppIcons::iconSource(const QString &identity)
{
    const auto cached = m_resolvedSources.constFind(identity);
    if (cached != m_resolvedSources.constEnd()) {
        return cached.value();
    }
    const QString source = resolve(identity);
    m_resolvedSources.insert(identity, source);
    return source;
}

QString AppIcons::resolve(const QString &identity) const
{
    const auto desktopId = AppIdentity::desktopId(identity);
    if (!desktopId) {
        return {};
    }
    const auto entry = m_applications.entry(*desktopId);
    if (!entry || entry->icon.isEmpty()) {
        return {};
    }
    return sourceForIconName(entry->icon);
}

QString AppIcons::sourceForIconName(const QString &iconName) const
{
    if (QDir::isAbsolutePath(iconName)) {
        return QUrl::fromLocalFile(QDir::cleanPath(iconName)).toString();
    }
    if (!FileNames::isPlainFileName(iconName)) {
        return {};
    }
    if (iconName.startsWith(themeIconPrefix)) {
        return themeImageProvider + iconName;
    }
    const QString iconFile = installedIconFile(iconName);
    return iconFile.isEmpty() ? themeImageProvider + iconName : QUrl::fromLocalFile(iconFile).toString();
}

QString AppIcons::installedIconFile(const QString &iconName) const
{
    const QDir themeDir(m_iconThemeDir);
    for (const QString &size : launcherIconSizesLargestFirst) {
        const QString path = themeDir.filePath(size + QStringLiteral("/apps/") + iconName + iconFileSuffix);
        if (QFileInfo(path).isFile()) {
            return path;
        }
    }
    return {};
}
