#pragma once

#include "desktopentry.h"

#include <QString>

#include <optional>

class ApplicationsDirectory
{
public:
    explicit ApplicationsDirectory(QString path);

    [[nodiscard]] std::optional<DesktopEntry> entry(const QString &desktopId) const;

private:
    QString m_path;
};
