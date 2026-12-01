#pragma once

#include "agentsettings.h"

#include <QObject>

class DaemonSettingsModel : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool connected READ connected NOTIFY changed)
    Q_PROPERTY(bool known READ known NOTIFY changed)
    Q_PROPERTY(QString defaultAction READ defaultAction NOTIFY changed)
    Q_PROPERTY(QString logLevel READ logLevel NOTIFY changed)
    Q_PROPERTY(bool intercepting READ intercepting NOTIFY changed)

public:
    explicit DaemonSettingsModel(QObject *parent = nullptr);

    [[nodiscard]] bool connected() const;
    [[nodiscard]] bool known() const;
    [[nodiscard]] QString defaultAction() const;
    [[nodiscard]] QString logLevel() const;
    [[nodiscard]] bool intercepting() const;

    Q_INVOKABLE void setDefaultAction(const QString &action);
    Q_INVOKABLE void setLogLevel(const QString &level);
    Q_INVOKABLE void setIntercepting(bool intercepting);

    void apply(const AgentSettings &settings);

signals:
    void changed();
    void defaultActionChangeRequested(const QString &action);
    void logLevelChangeRequested(const QString &level);
    void interceptionChangeRequested(bool intercepting);

private:
    [[nodiscard]] bool changeable() const;

    DaemonState m_state;
};
