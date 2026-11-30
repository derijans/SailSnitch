#include "agentclient.h"

#include "agentbusaddress.h"
#include "agenterrors.h"
#include "connections/connectionjson.h"
#include "rules/rulejson.h"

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

void AgentClient::pendingQuestion(const QString &token)
{
    call(QStringLiteral("PendingQuestion"), {token}, [this, token](const QDBusMessage &reply) {
        const auto connection = ConnectionJson::parseConnection(firstStringArgument(reply));
        if (!connection) {
            reportUnreadableReply();
            return;
        }
        emit questionReceived(token, ConnectionJson::toVariantMap(*connection));
    });
}

void AgentClient::answerWith(const QString &token, const QString &action, const QString &duration,
                             const QString &scope)
{
    call(QStringLiteral("AnswerWith"), {token, action, duration, scope},
         [this, token](const QDBusMessage &) { emit questionAnswered(token); });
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
    QDBusMessage message = QDBusMessage::createMethodCall(AgentBusAddress::serviceName, AgentBusAddress::objectPath,
                                                          AgentBusAddress::interfaceName, method);
    message.setArguments(arguments);
    auto *watcher = new QDBusPendingCallWatcher(m_bus.asyncCall(message), this);
    connect(watcher, &QDBusPendingCallWatcher::finished, this,
            [this, onReply = std::move(onReply)](QDBusPendingCallWatcher *finished) {
                finished->deleteLater();
                if (finished->isError()) {
                    emit errorOccurred(AgentErrors::describe(finished->error()));
                    return;
                }
                onReply(finished->reply());
            });
}

void AgentClient::reportUnreadableReply()
{
    emit errorOccurred(tr("The SailSnitch agent sent data the app cannot read."));
}
