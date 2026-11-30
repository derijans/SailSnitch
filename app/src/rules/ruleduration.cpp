#include "ruleduration.h"

#include <QRegularExpression>

namespace {

constexpr qint64 secondsPerMinute = 60;
constexpr qint64 secondsPerHour = 60 * secondsPerMinute;
constexpr qint64 millisecondsPerSecond = 1000;

qint64 capturedNumber(const QRegularExpressionMatch &match, const QString &unit)
{
    return match.captured(unit).toLongLong();
}

}

std::optional<qint64> RuleDuration::timedLifetimeSeconds(const QString &duration)
{
    static const QRegularExpression hoursMinutesSeconds(
        QStringLiteral(R"(^(?:(?<hours>\d+)h)?(?:(?<minutes>\d+)m)?(?:(?<seconds>\d+)s)?$)"));
    const QRegularExpressionMatch match = hoursMinutesSeconds.match(duration);
    if (duration.isEmpty() || !match.hasMatch()) {
        return std::nullopt;
    }
    const qint64 lifetime = (capturedNumber(match, QStringLiteral("hours")) * secondsPerHour) +
                            (capturedNumber(match, QStringLiteral("minutes")) * secondsPerMinute) +
                            capturedNumber(match, QStringLiteral("seconds"));
    if (lifetime <= 0) {
        return std::nullopt;
    }
    return lifetime;
}

QDateTime RuleDuration::expiry(qint64 createdSecondsSinceEpoch, const QString &duration)
{
    const auto lifetime = timedLifetimeSeconds(duration);
    if (!lifetime || createdSecondsSinceEpoch <= 0) {
        return {};
    }
    return QDateTime::fromMSecsSinceEpoch((createdSecondsSinceEpoch + *lifetime) * millisecondsPerSecond);
}
