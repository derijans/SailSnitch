#pragma once

#include <QDateTime>
#include <QString>

struct Connection {
    QString protocol;
    QString destinationHost;
    QString destinationIp;
    quint32 destinationPort = 0;
    QString appIdentity;
    bool appVerified = false;
    QString processPath;
    quint32 processId = 0;
};

struct ConnectionEvent {
    QDateTime time;
    Connection connection;
    QString ruleName;
    QString ruleAction;
};
