#include "rules/rulematch.h"
#include "rules/rulematchcheck.h"

#include <QJsonArray>
#include <QJsonObject>
#include <QtTest>

class RuleMatchTest : public QObject
{
    Q_OBJECT

private slots:
    void readsAppAndDestinationList();
    void readsNetworkAsAddress();
    void refusesTreesTheFormCannotShow_data();
    void refusesTreesTheFormCannotShow();
    void writesSingleMatchWithoutList();
    void writesNetworkOrSingleAddress();
    void keepsAppOperatorVerbatim();
    void acceptsValidForms_data();
    void acceptsValidForms();
    void reportsInvalidForms_data();
    void reportsInvalidForms();
    void refusesRuleForEveryConnection();
};

namespace {

QJsonObject leafOfType(const char *type, QLatin1String operand, const QString &data)
{
    return {
        {QStringLiteral("type"), QLatin1String(type)},
        {QStringLiteral("operand"), operand},
        {QStringLiteral("data"), data},
    };
}

QJsonObject simple(QLatin1String operand, const QString &data)
{
    return leafOfType("simple", operand, data);
}

QJsonObject list(const QJsonArray &children)
{
    return {{QStringLiteral("type"), QStringLiteral("list")},
            {QStringLiteral("operand"), QStringLiteral("list")},
            {QStringLiteral("list"), children}};
}

QJsonObject browserApp()
{
    QJsonObject app = simple(QLatin1String("app.identity"), QStringLiteral("app:sailfish-browser"));
    app.insert(QStringLiteral("sensitive"), true);
    return app;
}

RuleMatch matchOf(const QString &host, const QString &address, const QString &port, const QString &protocol)
{
    RuleMatch match;
    match.appOperator = browserApp();
    match.host = host;
    match.address = address;
    match.port = port;
    match.protocol = protocol;
    return match;
}

}

void RuleMatchTest::readsAppAndDestinationList()
{
    const auto match = RuleMatch::fromOperator(list({
        browserApp(),
        simple(QLatin1String("dest.host"), QStringLiteral("jolla.com")),
        simple(QLatin1String("dest.port"), QStringLiteral("443")),
        simple(QLatin1String("protocol"), QStringLiteral("tcp")),
    }));

    QVERIFY(match.has_value());
    const RuleMatch read = match.value_or(RuleMatch());
    QCOMPARE(read.appOperator, browserApp());
    QCOMPARE(read.host, QStringLiteral("jolla.com"));
    QCOMPARE(read.port, QStringLiteral("443"));
    QCOMPARE(read.protocol, QStringLiteral("tcp"));
    QVERIFY(read.address.isEmpty());
}

void RuleMatchTest::readsNetworkAsAddress()
{
    const auto match =
        RuleMatch::fromOperator(leafOfType("network", QLatin1String("dest.network"), QStringLiteral("192.0.2.0/24")));

    QCOMPARE(match.value_or(RuleMatch()).address, QStringLiteral("192.0.2.0/24"));
}

void RuleMatchTest::refusesTreesTheFormCannotShow_data()
{
    QTest::addColumn<QJsonObject>("tree");

    QTest::newRow("regexp host") << leafOfType("regexp", QLatin1String("dest.host"), QStringLiteral("^a$"));
    QTest::newRow("process path") << simple(QLatin1String("process.path"), QStringLiteral("/usr/bin/curl"));
    QTest::newRow("two hosts") << list({simple(QLatin1String("dest.host"), QStringLiteral("a.com")),
                                        simple(QLatin1String("dest.host"), QStringLiteral("b.com"))});
    QTest::newRow("ip and network") << list(
        {simple(QLatin1String("dest.ip"), QStringLiteral("192.0.2.1")),
         leafOfType("network", QLatin1String("dest.network"), QStringLiteral("192.0.2.0/24"))});
    QTest::newRow("nested list") << list({list({browserApp()})});
    QTest::newRow("two apps") << list({browserApp(), browserApp()});
    QTest::newRow("empty host") << simple(QLatin1String("dest.host"), QString());
}

void RuleMatchTest::refusesTreesTheFormCannotShow()
{
    QFETCH(QJsonObject, tree);

    QVERIFY(!RuleMatch::fromOperator(tree).has_value());
}

void RuleMatchTest::writesSingleMatchWithoutList()
{
    RuleMatch match;
    match.port = QStringLiteral("53");

    QCOMPARE(match.toOperator(), simple(QLatin1String("dest.port"), QStringLiteral("53")));
}

void RuleMatchTest::writesNetworkOrSingleAddress()
{
    RuleMatch network;
    network.address = QStringLiteral("2001:db8::/32");
    RuleMatch single;
    single.address = QStringLiteral("2001:db8::1");

    QCOMPARE(network.toOperator(),
             leafOfType("network", QLatin1String("dest.network"), QStringLiteral("2001:db8::/32")));
    QCOMPARE(single.toOperator(), simple(QLatin1String("dest.ip"), QStringLiteral("2001:db8::1")));
}

void RuleMatchTest::keepsAppOperatorVerbatim()
{
    const RuleMatch match = matchOf(QStringLiteral("jolla.com"), QString(), QStringLiteral("443"), QString());

    const QJsonArray written = match.toOperator().value(QLatin1String("list")).toArray();

    QCOMPARE(written.size(), 3);
    QCOMPARE(written.at(0).toObject(), browserApp());
    QCOMPARE(RuleMatch::fromOperator(match.toOperator()).value_or(RuleMatch()).host, QStringLiteral("jolla.com"));
}

void RuleMatchTest::acceptsValidForms_data()
{
    QTest::addColumn<QString>("host");
    QTest::addColumn<QString>("address");
    QTest::addColumn<QString>("port");
    QTest::addColumn<QString>("protocol");

    QTest::newRow("app only") << QString() << QString() << QString() << QString();
    QTest::newRow("host and port") << QStringLiteral("cdn.jolla.com") << QString() << QStringLiteral("443")
                                   << QStringLiteral("tcp");
    QTest::newRow("ipv6 network") << QString() << QStringLiteral("2001:db8::/32") << QString() << QStringLiteral("udp6");
    QTest::newRow("highest port") << QString() << QStringLiteral("192.0.2.1") << QStringLiteral("65535") << QString();
}

void RuleMatchTest::acceptsValidForms()
{
    QFETCH(QString, host);
    QFETCH(QString, address);
    QFETCH(QString, port);
    QFETCH(QString, protocol);

    QCOMPARE(RuleMatchCheck::problemWith(matchOf(host, address, port, protocol)), QString());
}

void RuleMatchTest::reportsInvalidForms_data()
{
    QTest::addColumn<QString>("host");
    QTest::addColumn<QString>("address");
    QTest::addColumn<QString>("port");
    QTest::addColumn<QString>("protocol");

    QTest::newRow("host with space") << QStringLiteral("jolla com") << QString() << QString() << QString();
    QTest::newRow("host with empty label") << QStringLiteral("jolla..com") << QString() << QString() << QString();
    QTest::newRow("bad address") << QString() << QStringLiteral("192.0.2.300") << QString() << QString();
    QTest::newRow("bad network") << QString() << QStringLiteral("192.0.2.0/40") << QString() << QString();
    QTest::newRow("port zero") << QString() << QString() << QStringLiteral("0") << QString();
    QTest::newRow("port too high") << QString() << QString() << QStringLiteral("65536") << QString();
    QTest::newRow("port text") << QString() << QString() << QStringLiteral("https") << QString();
    QTest::newRow("unknown protocol") << QString() << QString() << QString() << QStringLiteral("icmp");
}

void RuleMatchTest::reportsInvalidForms()
{
    QFETCH(QString, host);
    QFETCH(QString, address);
    QFETCH(QString, port);
    QFETCH(QString, protocol);

    QVERIFY(!RuleMatchCheck::problemWith(matchOf(host, address, port, protocol)).isEmpty());
}

void RuleMatchTest::refusesRuleForEveryConnection()
{
    QVERIFY(!RuleMatchCheck::problemWith(RuleMatch()).isEmpty());
}

QTEST_GUILESS_MAIN(RuleMatchTest)
#include "tst_rulematch.moc"
