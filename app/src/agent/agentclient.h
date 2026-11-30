#pragma once

#include "connections/connection.h"
#include "rules/rule.h"

#include <QDBusConnection>
#include <QObject>
#include <QVariantMap>
#include <QVector>

#include <functional>

class QDBusMessage;

class AgentClient : public QObject
{
    Q_OBJECT

public:
    explicit AgentClient(QDBusConnection bus, QObject *parent = nullptr);

    Q_INVOKABLE void listRules();
    Q_INVOKABLE void setRule(const QString &ruleJson);
    Q_INVOKABLE void deleteRule(const QString &name);
    Q_INVOKABLE void recentConnections();
    Q_INVOKABLE void pendingQuestion(const QString &token);
    Q_INVOKABLE void answerWith(const QString &token, const QString &action, const QString &duration,
                                const QString &scope);

signals:
    void rulesListed(const QVector<Rule> &rules);
    void connectionsListed(const QVector<ConnectionEvent> &events);
    void questionReceived(const QString &token, const QVariantMap &connection);
    void ruleSaved();
    void ruleDeleted(const QString &name);
    void questionAnswered(const QString &token);
    void errorOccurred(const QString &message);

    void questionAsked(const QString &token);
    void rulesChanged();

private:
    using ReplyHandler = std::function<void(const QDBusMessage &reply)>;

    void subscribe(const QString &signalName, const char *forwardedSignal);
    void call(const QString &method, const QVariantList &arguments, ReplyHandler onReply);
    void reportUnreadableReply();

    QDBusConnection m_bus;
};
