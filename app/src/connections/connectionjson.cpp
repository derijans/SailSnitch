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

std::optional<Connection> ConnectionJson::parseConnection(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    if (!document.isObject()) {
        return std::nullopt;
    }
    return parseConnectionObject(document.object());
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
    };
}
