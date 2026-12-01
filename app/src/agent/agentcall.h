#pragma once

#include <QDBusConnection>
#include <QVariantList>

#include <functional>

class QDBusError;
class QDBusMessage;
class QObject;

namespace AgentCall {

using ReplyHandler = std::function<void(const QDBusMessage &reply)>;
using ErrorHandler = std::function<void(const QDBusError &error)>;

constexpr int defaultTimeoutMs = -1;

void call(QDBusConnection &bus, QObject *context, const QString &method, const QVariantList &arguments,
          ReplyHandler onReply, ErrorHandler onError, int timeoutMs = defaultTimeoutMs);
void subscribe(QDBusConnection &bus, const QString &signalName, QObject *receiver, const char *slot);
QByteArray firstStringArgument(const QDBusMessage &reply);

}
