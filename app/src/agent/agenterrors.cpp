#include "agenterrors.h"

#include "agentbusaddress.h"

#include <QCoreApplication>
#include <QDBusError>

#include <array>

namespace {

struct AgentErrorText {
    const char *reason;
    const char *text;
    bool showsDetail;
};

constexpr const char *unknownQuestionReason = "UnknownQuestion";

constexpr std::array agentErrorTexts{
    AgentErrorText{"RuleRejected", QT_TRANSLATE_NOOP("AgentErrors", "The firewall rejected the rule: %1"), true},
    AgentErrorText{"DaemonUnavailable",
                   QT_TRANSLATE_NOOP("AgentErrors", "The firewall service is not reachable. Try again later."), false},
    AgentErrorText{"InvalidRule", QT_TRANSLATE_NOOP("AgentErrors", "The rule is not valid: %1"), true},
    AgentErrorText{"InvalidAnswer", QT_TRANSLATE_NOOP("AgentErrors", "The answer is not valid: %1"), true},
    AgentErrorText{unknownQuestionReason, QT_TRANSLATE_NOOP("AgentErrors", "This question is no longer open."), false},
    AgentErrorText{"InvalidSetting", QT_TRANSLATE_NOOP("AgentErrors", "The setting is not valid: %1"), true},
    AgentErrorText{"SettingRejected", QT_TRANSLATE_NOOP("AgentErrors", "The firewall rejected the setting: %1"), true},
    AgentErrorText{"SettingNotSaved", QT_TRANSLATE_NOOP("AgentErrors", "The SailSnitch agent could not save the setting: %1"), true},
    AgentErrorText{"FirewallChangeRejected", QT_TRANSLATE_NOOP("AgentErrors", "The firewall service refused: %1"), true},
    AgentErrorText{"Internal", QT_TRANSLATE_NOOP("AgentErrors", "The SailSnitch agent failed: %1"), true},
};

QString translated(const char *key)
{
    return QCoreApplication::translate("AgentErrors", key);
}

QString agentErrorPrefix()
{
    return AgentBusAddress::interfaceName + QStringLiteral(".Error.");
}

const AgentErrorText *findAgentErrorText(const QString &errorName)
{
    const QString prefix = agentErrorPrefix();
    for (const auto &entry : agentErrorTexts) {
        if (errorName == prefix + QLatin1String(entry.reason)) {
            return &entry;
        }
    }
    return nullptr;
}

QString describeAgentError(const QDBusError &error)
{
    const AgentErrorText *known = findAgentErrorText(error.name());
    if (known == nullptr) {
        return translated(QT_TRANSLATE_NOOP("AgentErrors", "The SailSnitch agent reported an error: %1"))
            .arg(error.message());
    }
    return known->showsDetail ? translated(known->text).arg(error.message()) : translated(known->text);
}

QString describeBusError(const QDBusError &error)
{
    switch (error.type()) {
    case QDBusError::ServiceUnknown:
        return translated(QT_TRANSLATE_NOOP("AgentErrors", "The SailSnitch agent is not running."));
    case QDBusError::NoReply:
    case QDBusError::Timeout:
    case QDBusError::TimedOut:
        return translated(QT_TRANSLATE_NOOP("AgentErrors", "The SailSnitch agent did not answer in time."));
    default:
        return translated(QT_TRANSLATE_NOOP("AgentErrors", "The call to the SailSnitch agent failed: %1"))
            .arg(error.message());
    }
}

}

QString AgentErrors::describe(const QDBusError &error)
{
    return error.name().startsWith(agentErrorPrefix()) ? describeAgentError(error) : describeBusError(error);
}

bool AgentErrors::isUnknownQuestion(const QDBusError &error)
{
    return error.name() == agentErrorPrefix() + QLatin1String(unknownQuestionReason);
}
