#include "firewallreport.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

namespace {

std::optional<ChainCount> parseChainCount(const QJsonValue &value)
{
    if (!value.isObject()) {
        return std::nullopt;
    }
    const QJsonObject object = value.toObject();
    return ChainCount{object.value(QStringLiteral("policy")).toString(), object.value(QStringLiteral("rules")).toInt()};
}

ChainDifference parseDifference(const QString &family, const QJsonObject &object)
{
    ChainDifference difference;
    difference.family = family;
    difference.table = object.value(QStringLiteral("table")).toString();
    difference.chain = object.value(QStringLiteral("chain")).toString();
    difference.nameHidden = object.value(QStringLiteral("nameHidden")).toBool();
    difference.saved = parseChainCount(object.value(QStringLiteral("saved")));
    difference.live = parseChainCount(object.value(QStringLiteral("live")));
    return difference;
}

void parseBackup(const QJsonValue &value, FirewallReport &report)
{
    if (!value.isObject()) {
        return;
    }
    const QJsonObject backup = value.toObject();
    report.hasBackup = true;
    report.backupSavedAt = QDateTime::fromString(backup.value(QStringLiteral("savedUtc")).toString(), Qt::ISODate);
    report.backupOsVersion = backup.value(QStringLiteral("osVersion")).toString();
}

void parseFamilies(const QJsonArray &families, FirewallReport &report)
{
    for (const QJsonValue familyValue : families) {
        const QJsonObject family = familyValue.toObject();
        const QString name = family.value(QStringLiteral("family")).toString();
        const QJsonArray differences = family.value(QStringLiteral("differences")).toArray();
        for (const QJsonValue difference : differences) {
            report.differences.append(parseDifference(name, difference.toObject()));
        }
    }
}

}

std::optional<FirewallReport> FirewallReportJson::parse(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    const QJsonObject root = document.object();
    const QJsonValue intercepting = root.value(QStringLiteral("intercepting"));
    if (!document.isObject() || !intercepting.isBool()) {
        return std::nullopt;
    }
    FirewallReport report;
    report.intercepting = intercepting.toBool();
    report.sailSnitchEntries = root.value(QStringLiteral("sailSnitchEntries")).toInt();
    parseBackup(root.value(QStringLiteral("backup")), report);
    parseFamilies(root.value(QStringLiteral("families")).toArray(), report);
    return report;
}
