#pragma once

#include <QJsonObject>
#include <QString>

struct Rule {
    qint64 created = 0;
    QString name;
    QString description;
    QString action;
    QString duration;
    bool enabled = false;
    bool precedence = false;
    bool nolog = false;
    QJsonObject ruleOperator;
    QString appIdentity;
    QString destination;
};

inline bool operator==(const Rule &left, const Rule &right)
{
    return left.created == right.created && left.name == right.name && left.description == right.description &&
           left.action == right.action && left.duration == right.duration && left.enabled == right.enabled &&
           left.precedence == right.precedence && left.nolog == right.nolog &&
           left.ruleOperator == right.ruleOperator && left.appIdentity == right.appIdentity &&
           left.destination == right.destination;
}

inline bool operator!=(const Rule &left, const Rule &right)
{
    return !(left == right);
}
