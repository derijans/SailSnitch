#include "agentclient.h"

#include "agentbusaddress.h"
#include "agenterrors.h"
#include "connections/connectionjson.h"
#include "rules/rulejson.h"

#include <QDBusError>
#include <QDBusMessage>
#include <QDBusPendingCallWatcher>

#include <utility>

namespace {

QByteArray firstStringArgument(const QDBusMessage &reply)
{
    return reply.arguments().value(0).toString().toUtf8();
}

}

AgentClient::AgentClient(QDBusConnection bus, QObject *parent)
    : QObject(parent)
    , m_bus(std::move(bus))
{
    subscribe(QStringLiteral("QuestionAsked"), SIGNAL(questionAsked(QString)));
    subscribe(QStringLiteral("RulesChanged"), SIGNAL(rulesChanged()));
}

void AgentClient::listRules()
{
    call(QStringLiteral("ListRules"), {}, [this](const QDBusMessage &reply) {
        const auto rules = RuleJson::parseList(firstStringArgument(reply));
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
        const auto events = ConnectionJson::parseEvents(firstStringArgument(reply));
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
        const auto details = ConnectionJson::parseQuestionDetails(firstStringArgument(reply));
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

void AgentClient::subscribe(const QString &signalName, const char *forwardedSignal)
{
    const bool connected = m_bus.connect(AgentBusAddress::serviceName, AgentBusAddress::objectPath,
                                         AgentBusAddress::interfaceName, signalName, this, forwardedSignal);
    if (!connected) {
        qWarning("Cannot subscribe to agent signal %s", qUtf8Printable(signalName));
    }
}

void AgentClient::call(const QString &method, const QVariantList &arguments, ReplyHandler onReply)
{
    call(method, arguments, std::move(onReply), [this](const QDBusError &error) { reportError(error); });
}

void AgentClient::call(const QString &method, const QVariantList &arguments, ReplyHandler onReply,
                       ErrorHandler onError)
{
    QDBusMessage message = QDBusMessage::createMethodCall(AgentBusAddress::serviceName, AgentBusAddress::objectPath,
                                                          AgentBusAddress::interfaceName, method);
    message.setArguments(arguments);
    auto *watcher = new QDBusPendingCallWatcher(m_bus.asyncCall(message), this);
    connect(watcher, &QDBusPendingCallWatcher::finished, this,
            [onReply = std::move(onReply), onError = std::move(onError)](QDBusPendingCallWatcher *finished) {
                finished->deleteLater();
                if (finished->isError()) {
                    onError(finished->error());
                    return;
                }
                onReply(finished->reply());
            });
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
