#pragma once

#include <QHash>
#include <QString>

#include <optional>

class AppNames
{
public:
    explicit AppNames(QString applicationsDir = QStringLiteral("/usr/share/applications"));

    QString displayName(const QString &identity);

private:
    [[nodiscard]] QString resolve(const QString &identity) const;
    [[nodiscard]] std::optional<QString> desktopName(const QString &desktopId) const;

    QString m_applicationsDir;
    QHash<QString, QString> m_resolvedNames;
};
