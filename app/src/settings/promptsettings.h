#pragma once

#include "agentsettings.h"

#include <QObject>
#include <QStringList>

class PromptSettings : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool loaded READ loaded NOTIFY changed)
    Q_PROPERTY(QString action READ action NOTIFY changed)
    Q_PROPERTY(QString duration READ duration NOTIFY changed)
    Q_PROPERTY(QString target READ target NOTIFY changed)
    Q_PROPERTY(QStringList alsoMatch READ alsoMatch NOTIFY changed)
    Q_PROPERTY(int timeoutSeconds READ timeoutSeconds NOTIFY changed)
    Q_PROPERTY(int quietPeriodSeconds READ quietPeriodSeconds NOTIFY changed)
    Q_PROPERTY(int timeoutMinSeconds READ timeoutMinSeconds NOTIFY changed)
    Q_PROPERTY(int timeoutMaxSeconds READ timeoutMaxSeconds NOTIFY changed)
    Q_PROPERTY(int quietPeriodMaxSeconds READ quietPeriodMaxSeconds NOTIFY changed)

public:
    explicit PromptSettings(QObject *parent = nullptr);

    [[nodiscard]] bool loaded() const;
    [[nodiscard]] QString action() const;
    [[nodiscard]] QString duration() const;
    [[nodiscard]] QString target() const;
    [[nodiscard]] QStringList alsoMatch() const;
    [[nodiscard]] int timeoutSeconds() const;
    [[nodiscard]] int quietPeriodSeconds() const;
    [[nodiscard]] int timeoutMinSeconds() const;
    [[nodiscard]] int timeoutMaxSeconds() const;
    [[nodiscard]] int quietPeriodMaxSeconds() const;

    Q_INVOKABLE void setAction(const QString &action);
    Q_INVOKABLE void setDuration(const QString &duration);
    Q_INVOKABLE void setTarget(const QString &target);
    Q_INVOKABLE void setFieldChecked(const QString &field, bool checked);
    Q_INVOKABLE void setTimeoutSeconds(int seconds);
    Q_INVOKABLE void setQuietPeriodSeconds(int seconds);

    void apply(const AgentSettings &settings);

signals:
    void changed();
    void defaultsLoaded(const PromptDefaults &defaults);
    void defaultsChangeRequested(const QString &defaultsJson);
    void timeoutChangeRequested(uint seconds);
    void quietPeriodChangeRequested(uint seconds);

private:
    void requestDefaults(const PromptDefaults &defaults);

    bool m_loaded = false;
    AgentSettings m_settings;
};
