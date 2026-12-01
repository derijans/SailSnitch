#include "agentcall.h"

#include "agentbusaddress.h"

#include <QDBusError>
#include <QDBusMessage>
#include <QDBusPendingCallWatcher>

#include <utility>

void AgentCall::call(QDBusConnection &bus, QObject *context, const QString &method, const QVariantList &arguments,
                     ReplyHandler onReply, ErrorHandler onError, int timeoutMs)
{
    QDBusMessage message = QDBusMessage::createMethodCall(AgentBusAddress::serviceName, AgentBusAddress::objectPath,
                                                          AgentBusAddress::interfaceName, method);
    message.setArguments(arguments);
    auto *watcher = new QDBusPendingCallWatcher(bus.asyncCall(message, timeoutMs), context);
    QObject::connect(watcher, &QDBusPendingCallWatcher::finished, context,
                     [onReply = std::move(onReply), onError = std::move(onError)](QDBusPendingCallWatcher *finished) {
                         finished->deleteLater();
                         if (finished->isError()) {
                             onError(finished->error());
                             return;
                         }
                         onReply(finished->reply());
                     });
}

void AgentCall::subscribe(QDBusConnection &bus, const QString &signalName, QObject *receiver, const char *slot)
{
    const bool connected = bus.connect(AgentBusAddress::serviceName, AgentBusAddress::objectPath,
                                       AgentBusAddress::interfaceName, signalName, receiver, slot);
    if (!connected) {
        qWarning("Cannot subscribe to agent signal %s", qUtf8Printable(signalName));
    }
}

QByteArray AgentCall::firstStringArgument(const QDBusMessage &reply)
{
    return reply.arguments().value(0).toString().toUtf8();
}
