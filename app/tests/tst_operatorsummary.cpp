#include "rules/operatorsummary.h"
#include "rules/ruleappstate.h"

#include <QJsonArray>
#include <QJsonObject>
#include <QtTest>

class OperatorSummaryTest : public QObject
{
    Q_OBJECT

private slots:
    void describesEachOperatorOnItsOwnLine();
    void indentsNestedLists();
    void describesAppState_data();
    void describesAppState();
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

QJsonObject list(const QJsonArray &children)
{
    return {{QStringLiteral("type"), QStringLiteral("list")},
            {QStringLiteral("operand"), QStringLiteral("list")},
            {QStringLiteral("list"), children}};
}

}

void OperatorSummaryTest::describesEachOperatorOnItsOwnLine()
{
    const QString summary = OperatorSummary::describe(list({
        leafOfType("simple", QLatin1String("app.identity"), QStringLiteral("app:sailfish-browser")),
        leafOfType("regexp", QLatin1String("dest.host"), QStringLiteral(R"(^(.*\.)?jolla\.com$)")),
    }));

    QCOMPARE(summary, QStringLiteral("all of:\n"
                                     "    app.identity is app:sailfish-browser\n"
                                     R"(    dest.host matches ^(.*\.)?jolla\.com$)"));
}

void OperatorSummaryTest::indentsNestedLists()
{
    const QString summary = OperatorSummary::describe(list({list({
        leafOfType("network", QLatin1String("dest.network"), QStringLiteral("192.0.2.0/24")),
    })}));

    QCOMPARE(summary, QStringLiteral("all of:\n    all of:\n        dest.network is in 192.0.2.0/24"));
}

void OperatorSummaryTest::describesAppState_data()
{
    QTest::addColumn<QJsonObject>("appOperator");
    QTest::addColumn<QString>("expected");

    QTest::newRow("no app") << QJsonObject() << QStringLiteral("Applies to every app");
    QTest::newRow("sandboxed app") << leafOfType("simple", QLatin1String("app.identity"),
                                           QStringLiteral("app:sailfish-browser"))
                                   << QStringLiteral("Verified sandboxed app");
    QTest::newRow("service") << leafOfType("simple", QLatin1String("app.identity"),
                                     QStringLiteral("unit:connman.service"))
                             << QStringLiteral("Verified system service");
    QTest::newRow("program") << leafOfType("simple", QLatin1String("app.identity"),
                                     QStringLiteral("exe:/usr/bin/curl"))
                             << QStringLiteral("Program, identity not verified");
    QTest::newRow("pattern") << leafOfType("regexp", QLatin1String("app.identity"), QStringLiteral("^app:"))
                             << QStringLiteral("Pattern that can match several apps");
}

void OperatorSummaryTest::describesAppState()
{
    QFETCH(QJsonObject, appOperator);
    QFETCH(QString, expected);

    QCOMPARE(RuleAppState::describe(appOperator), expected);
}

QTEST_GUILESS_MAIN(OperatorSummaryTest)
#include "tst_operatorsummary.moc"
