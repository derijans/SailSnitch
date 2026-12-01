#pragma once

#include <QString>
#include <QStringList>

struct PromptDefaults {
    QString action = QStringLiteral("deny");
    QString duration = QStringLiteral("12h");
    QString target = QStringLiteral("app");
    QStringList alsoMatch;
};

struct SettingLimits {
    int promptTimeoutMinSeconds = 0;
    int promptTimeoutMaxSeconds = 0;
    int quietPeriodMaxSeconds = 0;
};

struct DaemonState {
    bool connected = false;
    bool known = false;
    QString defaultAction;
    QString logLevel;
    bool intercepting = false;
};

struct AgentSettings {
    PromptDefaults prompt;
    int promptTimeoutSeconds = 0;
    int quietPeriodSeconds = 0;
    SettingLimits limits;
    DaemonState daemon;
};

inline bool operator==(const PromptDefaults &left, const PromptDefaults &right)
{
    return left.action == right.action && left.duration == right.duration && left.target == right.target &&
           left.alsoMatch == right.alsoMatch;
}

inline bool operator==(const DaemonState &left, const DaemonState &right)
{
    return left.connected == right.connected && left.known == right.known &&
           left.defaultAction == right.defaultAction && left.logLevel == right.logLevel &&
           left.intercepting == right.intercepting;
}
