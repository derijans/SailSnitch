#include "rules/ruleduration.h"

#include <QtTest>

class RuleDurationTest : public QObject
{
    Q_OBJECT

private slots:
    void readsTimedLifetimes_data();
    void readsTimedLifetimes();
    void rejectsDurationsWithoutLifetime_data();
    void rejectsDurationsWithoutLifetime();
    void expiresAtCreationPlusLifetime();
    void hasNoExpiryWithoutCreationTime();
};

void RuleDurationTest::readsTimedLifetimes_data()
{
    QTest::addColumn<QString>("duration");
    QTest::addColumn<qint64>("seconds");

    QTest::newRow("seconds") << QStringLiteral("30s") << qint64(30);
    QTest::newRow("minutes") << QStringLiteral("15m") << qint64(900);
    QTest::newRow("hours") << QStringLiteral("24h") << qint64(86400);
    QTest::newRow("go canonical form") << QStringLiteral("1h30m0s") << qint64(5400);
}

void RuleDurationTest::readsTimedLifetimes()
{
    QFETCH(QString, duration);
    QFETCH(qint64, seconds);

    QCOMPARE(RuleDuration::timedLifetimeSeconds(duration).value_or(-1), seconds);
}

void RuleDurationTest::rejectsDurationsWithoutLifetime_data()
{
    QTest::addColumn<QString>("duration");

    QTest::newRow("always") << QStringLiteral("always");
    QTest::newRow("until restart") << QStringLiteral("until restart");
    QTest::newRow("once") << QStringLiteral("once");
    QTest::newRow("empty") << QString();
    QTest::newRow("zero") << QStringLiteral("0s");
    QTest::newRow("unit order") << QStringLiteral("5s1m");
}

void RuleDurationTest::rejectsDurationsWithoutLifetime()
{
    QFETCH(QString, duration);

    QVERIFY(!RuleDuration::timedLifetimeSeconds(duration).has_value());
}

void RuleDurationTest::expiresAtCreationPlusLifetime()
{
    const QDateTime expiry = RuleDuration::expiry(1764500000, QStringLiteral("5m"));

    QCOMPARE(expiry.toMSecsSinceEpoch(), Q_INT64_C(1764500300000));
    QVERIFY(!RuleDuration::expiry(1764500000, QStringLiteral("always")).isValid());
}

void RuleDurationTest::hasNoExpiryWithoutCreationTime()
{
    QVERIFY(!RuleDuration::expiry(0, QStringLiteral("5m")).isValid());
}

QTEST_GUILESS_MAIN(RuleDurationTest)
#include "tst_ruleduration.moc"
