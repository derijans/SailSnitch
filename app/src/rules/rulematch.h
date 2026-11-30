#pragma once

#include <QJsonObject>
#include <QString>
#include <QStringList>

#include <optional>

struct RuleMatch {
    QJsonObject appOperator;
    QString host;
    QString address;
    QString port;
    QString protocol;

    static std::optional<RuleMatch> fromOperator(const QJsonObject &ruleOperator);
    [[nodiscard]] QJsonObject toOperator() const;
    [[nodiscard]] bool matchesEverything() const;
};

namespace RuleMatchProtocols {

inline const QStringList known{
    QStringLiteral("tcp"),
    QStringLiteral("udp"),
    QStringLiteral("tcp6"),
    QStringLiteral("udp6"),
};

}
