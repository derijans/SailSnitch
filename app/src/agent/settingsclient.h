#pragma once

#include "settings/agentsettings.h"

#include <QDBusConnection>
#include <QObject>
#include <QVariantList>

class QDBusError;

class SettingsClient : public QObject
{
    Q_OBJECT

public:
    explicit SettingsClient(QDBusConnection bus, QObject *parent = nullptr);

    void setPromptDefaults(const QString &defaultsJson);
    void setPromptTimeout(uint seconds);
    void setQuietPeriod(uint seconds);
    void setDefaultAction(const QString &action);
    void setLogLevel(const QString &level);
    void setInterception(bool intercepting);

    void load();

signals:
    void agentSettingsChanged();
    void settingsLoaded(const AgentSettings &settings);
    void errorOccurred(const QString &message);

private:
    void change(const QString &method, const QVariantList &arguments);
    void reportAndReload(const QDBusError &error);

    QDBusConnection m_bus;
};
