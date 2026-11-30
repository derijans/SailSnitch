#pragma once

#include <QDateTime>
#include <QString>

#include <optional>

namespace RuleDuration {

std::optional<qint64> timedLifetimeSeconds(const QString &duration);
QDateTime expiry(qint64 createdSecondsSinceEpoch, const QString &duration);

}
