#pragma once

#include "applicationsdirectory.h"

#include <QHash>
#include <QString>

class AppIcons
{
public:
    explicit AppIcons(QString applicationsDir = QStringLiteral("/usr/share/applications"),
                      QString iconThemeDir = QStringLiteral("/usr/share/icons/hicolor"));

    QString iconSource(const QString &identity);

private:
    [[nodiscard]] QString resolve(const QString &identity) const;
    [[nodiscard]] QString sourceForIconName(const QString &iconName) const;
    [[nodiscard]] QString installedIconFile(const QString &iconName) const;

    ApplicationsDirectory m_applications;
    QString m_iconThemeDir;
    QHash<QString, QString> m_resolvedSources;
};
