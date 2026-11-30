#include "agent/agenterrors.h"

#include <QDBusError>
#include <QDBusMessage>
#include <QtTest>

class AgentErrorsTest : public QObject
{
    Q_OBJECT

private slots:
    void describesAgentErrors_data();
    void describesAgentErrors();
    void describesUnknownAgentReasonWithDetail();
    void describesMissingAgent();
    void describesTimeout();
    void describesOtherBusErrorsWithMessage();
    void recognizesUnknownQuestionOnlyFromAgent();
};

namespace {

QDBusError busError(const QString &name, const QString &message)
{
    return {QDBusMessage::createError(name, message)};
}

}

void AgentErrorsTest::describesAgentErrors_data()
{
    QTest::addColumn<QString>("reason");
    QTest::addColumn<QString>("detail");
    QTest::addColumn<QString>("expected");

    QTest::newRow("rejected rule shows daemon reason")
        << QStringLiteral("RuleRejected") << QStringLiteral("invalid rule name")
        << QStringLiteral("The firewall rejected the rule: invalid rule name");
    QTest::newRow("daemon unavailable hides internals")
        << QStringLiteral("DaemonUnavailable") << QStringLiteral("daemon is not connected")
        << QStringLiteral("The firewall service is not reachable. Try again later.");
    QTest::newRow("invalid rule shows parser reason")
        << QStringLiteral("InvalidRule") << QStringLiteral("unexpected token")
        << QStringLiteral("The rule is not valid: unexpected token");
    QTest::newRow("invalid answer shows reason")
        << QStringLiteral("InvalidAnswer") << QStringLiteral("unknown action \"maybe\"")
        << QStringLiteral("The answer is not valid: unknown action \"maybe\"");
    QTest::newRow("unknown question")
        << QStringLiteral("UnknownQuestion") << QStringLiteral("no open question for this token")
        << QStringLiteral("This question is no longer open.");
    QTest::newRow("internal error")
        << QStringLiteral("Internal") << QStringLiteral("marshal failed")
        << QStringLiteral("The SailSnitch agent failed: marshal failed");
}

void AgentErrorsTest::describesAgentErrors()
{
    QFETCH(QString, reason);
    QFETCH(QString, detail);
    QFETCH(QString, expected);

    const QDBusError error = busError(QStringLiteral("org.sailsnitch.Agent.Error.") + reason, detail);

    QCOMPARE(AgentErrors::describe(error), expected);
}

void AgentErrorsTest::describesUnknownAgentReasonWithDetail()
{
    const QDBusError error = busError(QStringLiteral("org.sailsnitch.Agent.Error.Future"), QStringLiteral("new case"));

    QCOMPARE(AgentErrors::describe(error), QStringLiteral("The SailSnitch agent reported an error: new case"));
}

void AgentErrorsTest::describesMissingAgent()
{
    const QDBusError error = busError(QStringLiteral("org.freedesktop.DBus.Error.ServiceUnknown"),
                                      QStringLiteral("The name org.sailsnitch.Agent was not provided"));

    QCOMPARE(AgentErrors::describe(error), QStringLiteral("The SailSnitch agent is not running."));
}

void AgentErrorsTest::describesTimeout()
{
    const QDBusError error = busError(QStringLiteral("org.freedesktop.DBus.Error.NoReply"), QStringLiteral("no reply"));

    QCOMPARE(AgentErrors::describe(error), QStringLiteral("The SailSnitch agent did not answer in time."));
}

void AgentErrorsTest::describesOtherBusErrorsWithMessage()
{
    const QDBusError error =
        busError(QStringLiteral("org.freedesktop.DBus.Error.AccessDenied"), QStringLiteral("Rejected send message"));

    QCOMPARE(AgentErrors::describe(error),
             QStringLiteral("The call to the SailSnitch agent failed: Rejected send message"));
}

void AgentErrorsTest::recognizesUnknownQuestionOnlyFromAgent()
{
    QVERIFY(AgentErrors::isUnknownQuestion(
        busError(QStringLiteral("org.sailsnitch.Agent.Error.UnknownQuestion"), QStringLiteral("expired"))));
    QVERIFY(!AgentErrors::isUnknownQuestion(
        busError(QStringLiteral("org.sailsnitch.Agent.Error.InvalidAnswer"), QStringLiteral("bad scope"))));
    QVERIFY(!AgentErrors::isUnknownQuestion(
        busError(QStringLiteral("org.example.Error.UnknownQuestion"), QStringLiteral("other service"))));
}

QTEST_GUILESS_MAIN(AgentErrorsTest)
#include "tst_agenterrors.moc"
