#include "rulejson.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

namespace {

const QString appIdentityOperand = QStringLiteral("app.identity");
const QStringList destinationOperands{
    QStringLiteral("dest.host"),
    QStringLiteral("dest.ip"),
    QStringLiteral("dest.network"),
};

void applyMatch(const QJsonObject &ruleOperator, Rule &rule)
{
    const QString operand = ruleOperator.value(QLatin1String("operand")).toString();
    const QString data = ruleOperator.value(QLatin1String("data")).toString();
    if (operand == appIdentityOperand && rule.appIdentity.isEmpty()) {
        rule.appIdentity = data;
    } else if (destinationOperands.contains(operand) && rule.destination.isEmpty()) {
        rule.destination = data;
    }
}

void collectMatches(const QJsonObject &topOperator, Rule &rule)
{
    QVector<QJsonObject> unvisited{topOperator};
    while (!unvisited.isEmpty()) {
        const QJsonObject ruleOperator = unvisited.takeFirst();
        applyMatch(ruleOperator, rule);
        const QJsonArray children = ruleOperator.value(QLatin1String("list")).toArray();
        for (const QJsonValue &child : children) {
            unvisited.append(child.toObject());
        }
    }
}

qint64 protojsonInt64(const QJsonValue &value)
{
    if (value.isString()) {
        return value.toString().toLongLong();
    }
    return static_cast<qint64>(value.toDouble());
}

Rule parseRule(const QJsonObject &object)
{
    Rule rule;
    rule.created = protojsonInt64(object.value(QLatin1String("created")));
    rule.name = object.value(QLatin1String("name")).toString();
    rule.description = object.value(QLatin1String("description")).toString();
    rule.action = object.value(QLatin1String("action")).toString();
    rule.duration = object.value(QLatin1String("duration")).toString();
    rule.enabled = object.value(QLatin1String("enabled")).toBool();
    rule.precedence = object.value(QLatin1String("precedence")).toBool();
    rule.nolog = object.value(QLatin1String("nolog")).toBool();
    rule.ruleOperator = object.value(QLatin1String("operator")).toObject();
    collectMatches(rule.ruleOperator, rule);
    return rule;
}

}

std::optional<QVector<Rule>> RuleJson::parseList(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    if (!document.isArray()) {
        return std::nullopt;
    }
    QVector<Rule> rules;
    const QJsonArray items = document.array();
    for (const QJsonValue &item : items) {
        if (item.isObject()) {
            rules.append(parseRule(item.toObject()));
        }
    }
    return rules;
}

QByteArray RuleJson::toJson(const Rule &rule)
{
    const QJsonObject object{
        {QStringLiteral("created"), QString::number(rule.created)},
        {QStringLiteral("name"), rule.name},
        {QStringLiteral("description"), rule.description},
        {QStringLiteral("enabled"), rule.enabled},
        {QStringLiteral("precedence"), rule.precedence},
        {QStringLiteral("nolog"), rule.nolog},
        {QStringLiteral("action"), rule.action},
        {QStringLiteral("duration"), rule.duration},
        {QStringLiteral("operator"), rule.ruleOperator},
    };
    return QJsonDocument(object).toJson(QJsonDocument::Compact);
}
