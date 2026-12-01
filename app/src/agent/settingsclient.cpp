#include "settingsclient.h"

#include "agentcall.h"
#include "agenterrors.h"
#include "settings/settingsjson.h"

#include <QDBusError>
#include <QDBusMessage>

#include <utility>

SettingsClient::SettingsClient(QDBusConnection bus, QObject *parent)
    : QObject(parent)
    , m_bus(std::move(bus))
{
    AgentCall::subscribe(m_bus, QStringLiteral("SettingsChanged"), this, SIGNAL(agentSettingsChanged()));
    connect(this, &SettingsClient::agentSettingsChanged, this, &SettingsClient::load);
}

void SettingsClient::load()
{
    const auto onReply = [this](const QDBusMessage &reply) {
        const auto settings = SettingsJson::parse(AgentCall::firstStringArgument(reply));
        if (!settings) {
            emit errorOccurred(tr("The SailSnitch agent sent settings the app cannot read."));
            return;
        }
        emit settingsLoaded(*settings);
    };
    AgentCall::call(m_bus, this, QStringLiteral("Settings"), {}, onReply,
                    [this](const QDBusError &error) { emit errorOccurred(AgentErrors::describe(error)); });
}

void SettingsClient::setPromptDefaults(const QString &defaultsJson)
{
    change(QStringLiteral("SetPromptDefaults"), {defaultsJson});
}

void SettingsClient::setPromptTimeout(uint seconds)
{
    change(QStringLiteral("SetPromptTimeout"), {seconds});
}

void SettingsClient::setQuietPeriod(uint seconds)
{
    change(QStringLiteral("SetQuietPeriod"), {seconds});
}

void SettingsClient::setDefaultAction(const QString &action)
{
    change(QStringLiteral("SetDefaultAction"), {action});
}

void SettingsClient::setLogLevel(const QString &level)
{
    change(QStringLiteral("SetLogLevel"), {level});
}

void SettingsClient::setInterception(bool intercepting)
{
    change(QStringLiteral("SetInterception"), {intercepting});
}

void SettingsClient::change(const QString &method, const QVariantList &arguments)
{
    AgentCall::call(m_bus, this, method, arguments, [](const QDBusMessage &) {},
                    [this](const QDBusError &error) { reportAndReload(error); });
}

void SettingsClient::reportAndReload(const QDBusError &error)
{
    emit errorOccurred(AgentErrors::describe(error));
    load();
}
