#include "connections/connectionjson.h"

#include <QtTest>

class ConnectionJsonTest : public QObject
{
    Q_OBJECT

private slots:
    void readsEventWithConnectionAndRule();
    void leavesTimeInvalidWithoutTimestamp();
    void readsQuestionDetails();
    void exposesConnectionToQml();
    void rejectsMalformedEvents();
    void rejectsIncompleteQuestionDetails();
};

void ConnectionJsonTest::readsEventWithConnectionAndRule()
{
    const auto parsed = ConnectionJson::parseEvents(R"([{
        "time": "2026-11-30 10:00:00",
        "unixnano": "1764496800123456789",
        "connection": {
            "protocol": "tcp",
            "dstIp": "93.184.215.14",
            "dstHost": "example.org",
            "dstPort": 443,
            "processId": 4242,
            "processPath": "/usr/bin/curl",
            "appIdentity": "exe:/usr/bin/curl"
        },
        "rule": {"name": "allow-always-exe--usr-bin-curl-example.org", "action": "allow"}
    }])");

    QVERIFY(parsed.has_value());
    const QVector<ConnectionEvent> events = parsed.value_or(QVector<ConnectionEvent>());
    QCOMPARE(events.size(), 1);
    const ConnectionEvent &event = events.first();
    QCOMPARE(event.time.toMSecsSinceEpoch(), Q_INT64_C(1764496800123));
    QCOMPARE(event.connection.protocol, QStringLiteral("tcp"));
    QCOMPARE(event.connection.destinationHost, QStringLiteral("example.org"));
    QCOMPARE(event.connection.destinationIp, QStringLiteral("93.184.215.14"));
    QCOMPARE(event.connection.destinationPort, 443U);
    QCOMPARE(event.connection.processId, 4242U);
    QCOMPARE(event.connection.processPath, QStringLiteral("/usr/bin/curl"));
    QCOMPARE(event.connection.appIdentity, QStringLiteral("exe:/usr/bin/curl"));
    QVERIFY(!event.connection.appVerified);
    QCOMPARE(event.ruleName, QStringLiteral("allow-always-exe--usr-bin-curl-example.org"));
    QCOMPARE(event.ruleAction, QStringLiteral("allow"));
}

void ConnectionJsonTest::leavesTimeInvalidWithoutTimestamp()
{
    const QVector<ConnectionEvent> events =
        ConnectionJson::parseEvents(R"([{"connection": {"protocol": "udp"}}])").value_or(QVector<ConnectionEvent>());

    QCOMPARE(events.size(), 1);
    QVERIFY(!events.first().time.isValid());
}

void ConnectionJsonTest::readsQuestionDetails()
{
    const auto parsed = ConnectionJson::parseQuestionDetails(R"({
        "connection": {
            "protocol": "tcp",
            "dstIp": "2606:2800:21f:cb07:6820:80da:af6b:8b2c",
            "dstPort": 80,
            "userId": 100000,
            "processId": 777,
            "processArgs": ["/usr/bin/sailfish-browser", "--private"],
            "processChecksums": {"process.hash.md5": "0123abcd"},
            "appIdentity": "app:sailfish-browser",
            "appVerified": true
        },
        "deadlineUnixMs": 1764500100000
    })");

    QVERIFY(parsed.has_value());
    const QuestionDetails details = parsed.value_or(QuestionDetails());
    QCOMPARE(details.deadline.toMSecsSinceEpoch(), Q_INT64_C(1764500100000));
    const Connection &connection = details.connection;
    QVERIFY(connection.destinationHost.isEmpty());
    QCOMPARE(connection.destinationIp, QStringLiteral("2606:2800:21f:cb07:6820:80da:af6b:8b2c"));
    QCOMPARE(connection.destinationPort, 80U);
    QCOMPARE(connection.userId, 100000U);
    QCOMPARE(connection.processArgs, (QStringList{QStringLiteral("/usr/bin/sailfish-browser"), QStringLiteral("--private")}));
    QVERIFY(connection.hasChecksum);
    QVERIFY(connection.appVerified);
}

void ConnectionJsonTest::exposesConnectionToQml()
{
    Connection connection;
    connection.destinationHost = QStringLiteral("jolla.com");
    connection.destinationPort = 443;
    connection.appIdentity = QStringLiteral("app:sailfish-browser");
    connection.appVerified = true;

    const QVariantMap map = ConnectionJson::toVariantMap(connection);

    QCOMPARE(map.value(QStringLiteral("destinationHost")).toString(), QStringLiteral("jolla.com"));
    QCOMPARE(map.value(QStringLiteral("destinationPort")).toUInt(), 443U);
    QCOMPARE(map.value(QStringLiteral("appIdentity")).toString(), QStringLiteral("app:sailfish-browser"));
    QVERIFY(map.value(QStringLiteral("appVerified")).toBool());
}

void ConnectionJsonTest::rejectsMalformedEvents()
{
    QVERIFY(!ConnectionJson::parseEvents("not json").has_value());
}

void ConnectionJsonTest::rejectsIncompleteQuestionDetails()
{
    QVERIFY(!ConnectionJson::parseQuestionDetails("[]").has_value());
    QVERIFY(!ConnectionJson::parseQuestionDetails(R"({"connection": {"protocol": "tcp"}})").has_value());
    QVERIFY(!ConnectionJson::parseQuestionDetails(R"({"deadlineUnixMs": 1})").has_value());
}

QTEST_GUILESS_MAIN(ConnectionJsonTest)
#include "tst_connectionjson.moc"
