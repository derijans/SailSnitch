#include "appnames.h"

#include "desktopentry.h"

#include <QDir>
#include <QFile>
#include <QFileInfo>

#include <utility>

namespace {

const QString appPrefix = QStringLiteral("app:");
const QString unitPrefix = QStringLiteral("unit:");
const QString exePrefix = QStringLiteral("exe:");
const QString desktopFileSuffix = QStringLiteral(".desktop");

bool isPlainFileName(const QString &name)
{
    return !name.isEmpty() && !name.startsWith(QLatin1Char('.')) && !name.contains(QLatin1Char('/'));
}

}

AppNames::AppNames(QString applicationsDir)
    : m_applicationsDir(std::move(applicationsDir))
{
}

QString AppNames::displayName(const QString &identity)
{
    const auto cached = m_resolvedNames.constFind(identity);
    if (cached != m_resolvedNames.constEnd()) {
        return cached.value();
    }
    const QString name = resolve(identity);
    m_resolvedNames.insert(identity, name);
    return name;
}

QString AppNames::resolve(const QString &identity) const
{
    if (identity.startsWith(appPrefix)) {
        const QString desktopId = identity.mid(appPrefix.size());
        return desktopName(desktopId).value_or(desktopId);
    }
    if (identity.startsWith(unitPrefix)) {
        return identity.mid(unitPrefix.size());
    }
    if (identity.startsWith(exePrefix)) {
        return QFileInfo(identity.mid(exePrefix.size())).fileName();
    }
    return identity;
}

std::optional<QString> AppNames::desktopName(const QString &desktopId) const
{
    if (!isPlainFileName(desktopId)) {
        return std::nullopt;
    }
    QFile desktopFile(QDir(m_applicationsDir).filePath(desktopId + desktopFileSuffix));
    if (!desktopFile.open(QIODevice::ReadOnly | QIODevice::Text)) {
        return std::nullopt;
    }
    return DesktopEntry::readName(desktopFile);
}
