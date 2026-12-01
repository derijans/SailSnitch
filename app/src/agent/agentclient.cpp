#include "agentclient.h"

#include "agentcall.h"
#include "agenterrors.h"
#include "connections/connectionjson.h"
#include "rules/rulejson.h"

#include <QDBusError>
#include <QDBusMessage>

#include <utility>

AgentClient::AgentClient(QDBusConnection bus, QObject *parent)
    : QObject(parent)
    , m_bus(std::move(bus))
{
    AgentCall::subscribe(m_bus, QStringLiteral("QuestionAsked"), this, SIGNAL(questionAsked(QString)));
    AgentCall::subscribe(m_bus, QStringLiteral("RulesChanged"), this, SIGNAL(rulesChanged()));
}

void AgentClient::listRules()
{
    call(QStringLiteral("ListRules"), {}, [this](const QDBusMessage &reply) {
        const auto rules = RuleJson::parseList(AgentCall::firstStringArgument(reply));
        if (!rules) {
            reportUnreadableReply();
            return;
        }
        emit rulesListed(*rules);
    });
}

void AgentClient::setRule(const QString &ruleJson)
{
    call(QStringLiteral("SetRule"), {ruleJson}, [this](const QDBusMessage &) { emit ruleSaved(); });
}

void AgentClient::deleteRule(const QString &name)
{
    call(QStringLiteral("DeleteRule"), {name}, [this, name](const QDBusMessage &) { emit ruleDeleted(name); });
}

void AgentClient::recentConnections()
{
    call(QStringLiteral("RecentConnections"), {}, [this](const QDBusMessage &reply) {
        const auto events = ConnectionJson::parseEvents(AgentCall::firstStringArgument(reply));
        if (!events) {
            reportUnreadableReply();
            return;
        }
        emit connectionsListed(*events);
    });
}

void AgentClient::questionDetails(const QString &token)
{
    const auto onReply = [this, token](const QDBusMessage &reply) {
        const auto details = ConnectionJson::parseQuestionDetails(AgentCall::firstStringArgument(reply));
        if (!details) {
            reportUnreadableReply();
            return;
        }
        emit questionReceived(token, *details);
    };
    call(QStringLiteral("QuestionDetails"), {token}, onReply, reportingExpiryOf(token));
}

void AgentClient::answerRule(const QString &token, const QString &answerJson)
{
    call(QStringLiteral("AnswerRule"), {token, answerJson},
         [this, token](const QDBusMessage &) { emit questionAnswered(token); }, reportingExpiryOf(token));
}

void AgentClient::call(const QString &method, const QVariantList &arguments, ReplyHandler onReply)
{
    call(method, arguments, std::move(onReply), [this](const QDBusError &error) { reportError(error); });
}

void AgentClient::call(const QString &method, const QVariantList &arguments, ReplyHandler onReply,
                       ErrorHandler onError)
{
    AgentCall::call(m_bus, this, method, arguments, std::move(onReply), std::move(onError));
}

void AgentClient::reportError(const QDBusError &error)
{
    emit errorOccurred(AgentErrors::describe(error));
}

AgentClient::ErrorHandler AgentClient::reportingExpiryOf(const QString &token)
{
    return [this, token](const QDBusError &error) {
        reportError(error);
        if (AgentErrors::isUnknownQuestion(error)) {
            emit questionExpired(token);
        }
    };
}

void AgentClient::reportUnreadableReply()
{
    emit errorOccurred(tr("The SailSnitch agent sent data the app cannot read."));
}
