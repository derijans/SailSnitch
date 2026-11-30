#pragma once

#include <QDateTime>
#include <QString>
#include <QStringList>

struct Connection {
    QString protocol;
    QString destinationHost;
    QString destinationIp;
    quint32 destinationPort = 0;
    QString appIdentity;
    bool appVerified = false;
    QString processPath;
    quint32 processId = 0;
    quint32 userId = 0;
    QStringList processArgs;
    bool hasChecksum = false;
};

struct QuestionDetails {
    Connection connection;
    QDateTime deadline;
};

struct ConnectionEvent {
    QDateTime time;
    Connection connection;
    QString ruleName;
    QString ruleAction;
};

inline bool operator==(const Connection &left, const Connection &right)
{
    return left.protocol == right.protocol && left.destinationHost == right.destinationHost &&
           left.destinationIp == right.destinationIp && left.destinationPort == right.destinationPort &&
           left.appIdentity == right.appIdentity && left.appVerified == right.appVerified &&
           left.processPath == right.processPath && left.processId == right.processId &&
           left.userId == right.userId && left.processArgs == right.processArgs &&
           left.hasChecksum == right.hasChecksum;
}

inline bool operator==(const ConnectionEvent &left, const ConnectionEvent &right)
{
    return left.time == right.time && left.connection == right.connection && left.ruleName == right.ruleName &&
           left.ruleAction == right.ruleAction;
}
