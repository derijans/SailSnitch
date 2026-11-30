#include "rulematch.h"

#include <QJsonArray>
#include <QVector>

namespace {

const QString typeKey = QStringLiteral("type");
const QString operandKey = QStringLiteral("operand");
const QString dataKey = QStringLiteral("data");
const QString listKey = QStringLiteral("list");

const QString simpleType = QStringLiteral("simple");
const QString networkType = QStringLiteral("network");
const QString listType = QStringLiteral("list");

const QString appIdentityOperand = QStringLiteral("app.identity");
const QString hostOperand = QStringLiteral("dest.host");
const QString ipOperand = QStringLiteral("dest.ip");
const QString networkOperand = QStringLiteral("dest.network");
const QString portOperand = QStringLiteral("dest.port");
const QString protocolOperand = QStringLiteral("protocol");

const QChar networkPrefixSeparator = QLatin1Char('/');

QVector<QJsonObject> leavesOf(const QJsonObject &ruleOperator)
{
    if (ruleOperator.value(typeKey).toString() != listType) {
        return {ruleOperator};
    }
    QVector<QJsonObject> leaves;
    const QJsonArray children = ruleOperator.value(listKey).toArray();
    for (const QJsonValue &child : children) {
        leaves.append(child.toObject());
    }
    return leaves;
}

bool fillOnce(QString &field, const QString &value)
{
    if (!field.isEmpty() || value.isEmpty()) {
        return false;
    }
    field = value;
    return true;
}

bool applyLeaf(const QJsonObject &leaf, RuleMatch &match)
{
    const QString type = leaf.value(typeKey).toString();
    const QString operand = leaf.value(operandKey).toString();
    const QString data = leaf.value(dataKey).toString();
    if (operand == appIdentityOperand) {
        const bool firstAppMatch = match.appOperator.isEmpty();
        match.appOperator = leaf;
        return firstAppMatch;
    }
    if (type == networkType && operand == networkOperand) {
        return fillOnce(match.address, data);
    }
    if (type != simpleType) {
        return false;
    }
    if (operand == hostOperand) {
        return fillOnce(match.host, data);
    }
    if (operand == ipOperand) {
        return fillOnce(match.address, data);
    }
    if (operand == portOperand) {
        return fillOnce(match.port, data);
    }
    if (operand == protocolOperand) {
        return fillOnce(match.protocol, data);
    }
    return false;
}

QJsonObject leaf(const QString &type, const QString &operand, const QString &data)
{
    return {{typeKey, type}, {operandKey, operand}, {dataKey, data}};
}

QJsonObject addressLeaf(const QString &address)
{
    if (address.contains(networkPrefixSeparator)) {
        return leaf(networkType, networkOperand, address);
    }
    return leaf(simpleType, ipOperand, address);
}

}

std::optional<RuleMatch> RuleMatch::fromOperator(const QJsonObject &ruleOperator)
{
    RuleMatch match;
    const QVector<QJsonObject> leaves = leavesOf(ruleOperator);
    for (const QJsonObject &leaf : leaves) {
        if (!applyLeaf(leaf, match)) {
            return std::nullopt;
        }
    }
    return match;
}

QJsonObject RuleMatch::toOperator() const
{
    QJsonArray leaves;
    if (!appOperator.isEmpty()) {
        leaves.append(appOperator);
    }
    if (!host.isEmpty()) {
        leaves.append(leaf(simpleType, hostOperand, host));
    }
    if (!address.isEmpty()) {
        leaves.append(addressLeaf(address));
    }
    if (!port.isEmpty()) {
        leaves.append(leaf(simpleType, portOperand, port));
    }
    if (!protocol.isEmpty()) {
        leaves.append(leaf(simpleType, protocolOperand, protocol));
    }
    if (leaves.size() == 1) {
        return leaves.first().toObject();
    }
    return {{typeKey, listType}, {operandKey, listType}, {listKey, leaves}};
}

bool RuleMatch::matchesEverything() const
{
    return appOperator.isEmpty() && host.isEmpty() && address.isEmpty() && port.isEmpty() && protocol.isEmpty();
}
