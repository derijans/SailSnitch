#include "settingsjson.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

namespace {

bool hasText(const QJsonObject &object, const char *key)
{
    return object.value(QLatin1String(key)).isString();
}

bool hasNumber(const QJsonObject &object, const char *key)
{
    return object.value(QLatin1String(key)).isDouble();
}

int number(const QJsonObject &object, const char *key)
{
    return object.value(QLatin1String(key)).toInt();
}

QString text(const QJsonObject &object, const char *key)
{
    return object.value(QLatin1String(key)).toString();
}

bool flag(const QJsonObject &object, const char *key)
{
    return object.value(QLatin1String(key)).toBool();
}

QJsonObject member(const QJsonObject &object, const char *key)
{
    return object.value(QLatin1String(key)).toObject();
}

std::optional<PromptDefaults> parsePrompt(const QJsonObject &prompt)
{
    const QJsonValue alsoMatch = prompt.value(QLatin1String("alsoMatch"));
    if (!hasText(prompt, "action") || !hasText(prompt, "duration") || !hasText(prompt, "target") ||
        !alsoMatch.isArray()) {
        return std::nullopt;
    }
    QStringList fields;
    for (const auto &field : alsoMatch.toArray()) {
        fields.append(field.toString());
    }
    return PromptDefaults{text(prompt, "action"), text(prompt, "duration"), text(prompt, "target"), fields};
}

SettingLimits parseLimits(const QJsonObject &limits)
{
    return {number(limits, "promptTimeoutMinSeconds"), number(limits, "promptTimeoutMaxSeconds"),
            number(limits, "quietPeriodMaxSeconds")};
}

DaemonState parseDaemon(const QJsonObject &daemon)
{
    return {flag(daemon, "connected"), flag(daemon, "known"), text(daemon, "defaultAction"), text(daemon, "logLevel"),
            flag(daemon, "intercepting")};
}

}

std::optional<AgentSettings> SettingsJson::parse(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    const QJsonObject object = document.object();
    const auto prompt = parsePrompt(member(object, "prompt"));
    if (!document.isObject() || !prompt || !hasNumber(object, "promptTimeoutSeconds") ||
        !hasNumber(object, "quietPeriodSeconds")) {
        return std::nullopt;
    }
    return AgentSettings{*prompt, number(object, "promptTimeoutSeconds"), number(object, "quietPeriodSeconds"),
                         parseLimits(member(object, "limits")), parseDaemon(member(object, "daemon"))};
}

QByteArray SettingsJson::writePromptDefaults(const PromptDefaults &defaults)
{
    const QJsonObject object{
        {QStringLiteral("action"), defaults.action},
        {QStringLiteral("duration"), defaults.duration},
        {QStringLiteral("target"), defaults.target},
        {QStringLiteral("alsoMatch"), QJsonArray::fromStringList(defaults.alsoMatch)},
    };
    return QJsonDocument(object).toJson(QJsonDocument::Compact);
}
