#include "appnames.h"

#include "appidentity.h"

#include <QFileInfo>

#include <utility>

AppNames::AppNames(QString applicationsDir)
    : m_applications(std::move(applicationsDir))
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
    if (const auto desktopId = AppIdentity::desktopId(identity)) {
        return desktopName(*desktopId);
    }
    if (identity.startsWith(AppIdentity::unitPrefix)) {
        return identity.mid(AppIdentity::unitPrefix.size());
    }
    if (identity.startsWith(AppIdentity::exePrefix)) {
        return QFileInfo(identity.mid(AppIdentity::exePrefix.size())).fileName();
    }
    return identity;
}

QString AppNames::desktopName(const QString &desktopId) const
{
    const auto entry = m_applications.entry(desktopId);
    if (!entry || entry->name.isEmpty()) {
        return desktopId;
    }
    return entry->name;
}
