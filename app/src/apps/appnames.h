#pragma once

#include "applicationsdirectory.h"

#include <QHash>
#include <QString>

class AppNames
{
public:
    explicit AppNames(QString applicationsDir = QStringLiteral("/usr/share/applications"));

    QString displayName(const QString &identity);

private:
    [[nodiscard]] QString resolve(const QString &identity) const;
    [[nodiscard]] QString desktopName(const QString &desktopId) const;

    ApplicationsDirectory m_applications;
    QHash<QString, QString> m_resolvedNames;
};
