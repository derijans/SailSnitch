#pragma once

#include <QString>

#include <optional>

namespace AppIdentity {

inline const QString appPrefix = QStringLiteral("app:");
inline const QString unitPrefix = QStringLiteral("unit:");
inline const QString exePrefix = QStringLiteral("exe:");

std::optional<QString> desktopId(const QString &identity);

}
