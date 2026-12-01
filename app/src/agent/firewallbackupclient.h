#pragma once

#include "setup/firewallreport.h"

#include <QDBusConnection>
#include <QObject>

class QDBusError;

class FirewallBackupClient : public QObject
{
    Q_OBJECT

public:
    explicit FirewallBackupClient(QDBusConnection bus, QObject *parent = nullptr);

    void loadStatus();
    void removeSailSnitch();
    void restoreBackup();

signals:
    void reportReceived(const FirewallReport &report);
    void agentMissing();
    void errorOccurred(const QString &message);

private:
    void ask(const QString &method, int timeoutMs);
    void report(const QDBusError &error);

    QDBusConnection m_bus;
};
