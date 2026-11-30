#include "connectionjson.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

namespace {

constexpr qint64 nanosecondsPerMillisecond = 1000000;

quint32 unsignedField(const QJsonObject &object, QLatin1String key)
{
    const int value = object.value(key).toInt();
    return value > 0 ? static_cast<quint32>(value) : 0;
}

QStringList stringList(const QJsonArray &items)
{
    QStringList strings;
    for (const QJsonValue &item : items) {
        strings.append(item.toString());
    }
    return strings;
}

Connection parseConnectionObject(const QJsonObject &object)
{
    Connection connection;
    connection.protocol = object.value(QLatin1String("protocol")).toString();
    connection.destinationHost = object.value(QLatin1String("dstHost")).toString();
    connection.destinationIp = object.value(QLatin1String("dstIp")).toString();
    connection.destinationPort = unsignedField(object, QLatin1String("dstPort"));
    connection.appIdentity = object.value(QLatin1String("appIdentity")).toString();
    connection.appVerified = object.value(QLatin1String("appVerified")).toBool();
    connection.processPath = object.value(QLatin1String("processPath")).toString();
    connection.processId = unsignedField(object, QLatin1String("processId"));
    connection.userId = unsignedField(object, QLatin1String("userId"));
    connection.processArgs = stringList(object.value(QLatin1String("processArgs")).toArray());
    connection.hasChecksum = !object.value(QLatin1String("processChecksums"))
                                  .toObject()
                                  .value(QLatin1String("process.hash.md5"))
                                  .toString()
                                  .isEmpty();
    return connection;
}

QDateTime timeFromUnixNanoseconds(const QJsonValue &protojsonInt64)
{
    bool valid = false;
    const qint64 nanoseconds = protojsonInt64.toString().toLongLong(&valid);
    if (!valid) {
        return {};
    }
    return QDateTime::fromMSecsSinceEpoch(nanoseconds / nanosecondsPerMillisecond);
}

ConnectionEvent parseEventObject(const QJsonObject &object)
{
    const QJsonObject rule = object.value(QLatin1String("rule")).toObject();
    ConnectionEvent event;
    event.time = timeFromUnixNanoseconds(object.value(QLatin1String("unixnano")));
    event.connection = parseConnectionObject(object.value(QLatin1String("connection")).toObject());
    event.ruleName = rule.value(QLatin1String("name")).toString();
    event.ruleAction = rule.value(QLatin1String("action")).toString();
    return event;
}

}


std::optional<QVector<ConnectionEvent>> ConnectionJson::parseEvents(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    if (!document.isArray()) {
        return std::nullopt;
    }
    QVector<ConnectionEvent> events;
    const QJsonArray items = document.array();
    for (const QJsonValue &item : items) {
        if (item.isObject()) {
            events.append(parseEventObject(item.toObject()));
        }
    }
    return events;
}

QVariantMap ConnectionJson::toVariantMap(const Connection &connection)
{
    return {
        {QStringLiteral("protocol"), connection.protocol},
        {QStringLiteral("destinationHost"), connection.destinationHost},
        {QStringLiteral("destinationIp"), connection.destinationIp},
        {QStringLiteral("destinationPort"), connection.destinationPort},
        {QStringLiteral("appIdentity"), connection.appIdentity},
        {QStringLiteral("appVerified"), connection.appVerified},
        {QStringLiteral("processPath"), connection.processPath},
        {QStringLiteral("processId"), connection.processId},
        {QStringLiteral("userId"), connection.userId},
        {QStringLiteral("commandLine"), connection.processArgs.join(QLatin1Char(' '))},
    };
}

std::optional<QuestionDetails> ConnectionJson::parseQuestionDetails(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    const QJsonObject object = document.object();
    const QJsonValue connection = object.value(QLatin1String("connection"));
    const QJsonValue deadline = object.value(QLatin1String("deadlineUnixMs"));
    if (!document.isObject() || !connection.isObject() || !deadline.isDouble()) {
        return std::nullopt;
    }
    return QuestionDetails{parseConnectionObject(connection.toObject()),
                           QDateTime::fromMSecsSinceEpoch(static_cast<qint64>(deadline.toDouble()))};
}
