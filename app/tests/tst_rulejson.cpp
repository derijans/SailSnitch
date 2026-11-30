#include "rules/rulejson.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QtTest>

class RuleJsonTest : public QObject
{
    Q_OBJECT

private slots:
    void readsAnsweredRuleWithAppAndHost();
    void readsSystemRuleWithIdentityPattern();
    void readsDestinationOnlyRule();
    void treatsMissingEnabledAsDisabled();
    void skipsItemsThatAreNotRules();
    void rejectsMalformedJson();
    void rejectsObjectInsteadOfList();
    void readsFullRuleForEditing();
    void readsCreatedTimeAsNumber();
    void writesRuleThatReadsBackUnchanged();
    void writesCreatedTimeAsProtojsonString();
};

namespace {

Rule onlyRule(const QByteArray &json)
{
    const auto rules = RuleJson::parseList(json);
    if (!rules || rules->size() != 1) {
        qFatal("expected exactly one rule");
    }
    return rules->first();
}

}

void RuleJsonTest::readsAnsweredRuleWithAppAndHost()
{
    const Rule rule = onlyRule(R"([{
        "created": "1764460800",
        "name": "allow-always-app-sailfish-browser-plausible.io",
        "enabled": true,
        "action": "allow",
        "duration": "always",
        "operator": {"type": "list", "operand": "list", "list": [
            {"type": "simple", "operand": "app.identity", "data": "app:sailfish-browser", "sensitive": true},
            {"type": "simple", "operand": "dest.host", "data": "plausible.io"}
        ]}
    }])");

    QCOMPARE(rule.name, QStringLiteral("allow-always-app-sailfish-browser-plausible.io"));
    QCOMPARE(rule.action, QStringLiteral("allow"));
    QCOMPARE(rule.duration, QStringLiteral("always"));
    QVERIFY(rule.enabled);
    QCOMPARE(rule.appIdentity, QStringLiteral("app:sailfish-browser"));
    QCOMPARE(rule.destination, QStringLiteral("plausible.io"));
}

void RuleJsonTest::readsSystemRuleWithIdentityPattern()
{
    const Rule rule = onlyRule(R"([{
        "name": "000-allow-system-services",
        "description": "Allow verified systemd system services",
        "enabled": true,
        "action": "allow",
        "duration": "always",
        "operator": {"type": "regexp", "operand": "app.identity", "data": "^unit:", "sensitive": true}
    }])");

    QCOMPARE(rule.description, QStringLiteral("Allow verified systemd system services"));
    QCOMPARE(rule.appIdentity, QStringLiteral("^unit:"));
    QVERIFY(rule.destination.isEmpty());
}

void RuleJsonTest::readsDestinationOnlyRule()
{
    const Rule rule = onlyRule(R"([{
        "name": "000-allow-localhost",
        "enabled": true,
        "action": "allow",
        "duration": "always",
        "operator": {"type": "simple", "operand": "dest.ip", "data": "127.0.0.1"}
    }])");

    QVERIFY(rule.appIdentity.isEmpty());
    QCOMPARE(rule.destination, QStringLiteral("127.0.0.1"));
}

void RuleJsonTest::treatsMissingEnabledAsDisabled()
{
    const Rule rule = onlyRule(R"([{"name": "paused", "action": "deny", "duration": "always"}])");

    QVERIFY(!rule.enabled);
}

void RuleJsonTest::skipsItemsThatAreNotRules()
{
    const QVector<Rule> rules = RuleJson::parseList(R"([42, "text", {"name": "kept"}])").value_or(QVector<Rule>());

    QCOMPARE(rules.size(), 1);
    QCOMPARE(rules.first().name, QStringLiteral("kept"));
}

void RuleJsonTest::rejectsMalformedJson()
{
    QVERIFY(!RuleJson::parseList(R"([{"name": )").has_value());
}

void RuleJsonTest::rejectsObjectInsteadOfList()
{
    QVERIFY(!RuleJson::parseList(R"({"name": "single"})").has_value());
}

namespace {

const QByteArray importantRuleJson = R"([{
    "created": "1764460800",
    "name": "deny-always-app-sailfish-browser-plausible.io",
    "description": "tracker",
    "enabled": true,
    "precedence": true,
    "nolog": true,
    "action": "deny",
    "duration": "always",
    "operator": {"type": "list", "operand": "list", "list": [
        {"type": "simple", "operand": "app.identity", "data": "app:sailfish-browser", "sensitive": true},
        {"type": "regexp", "operand": "dest.host", "data": "^(.*\\.)?plausible\\.io$"}
    ]}
}])";

}

void RuleJsonTest::readsFullRuleForEditing()
{
    const Rule rule = onlyRule(importantRuleJson);

    QCOMPARE(rule.created, qint64(1764460800));
    QVERIFY(rule.precedence);
    QVERIFY(rule.nolog);
    const QJsonArray operands = rule.ruleOperator.value(QLatin1String("list")).toArray();
    QCOMPARE(operands.size(), 2);
    QCOMPARE(operands.at(1).toObject().value(QLatin1String("type")).toString(), QStringLiteral("regexp"));
}

void RuleJsonTest::readsCreatedTimeAsNumber()
{
    const Rule rule = onlyRule(R"([{"name": "numeric", "created": 1764460800}])");

    QCOMPARE(rule.created, qint64(1764460800));
}

void RuleJsonTest::writesRuleThatReadsBackUnchanged()
{
    const Rule original = onlyRule(importantRuleJson);

    const Rule reread = onlyRule("[" + RuleJson::toJson(original) + "]");

    QCOMPARE(reread.created, original.created);
    QCOMPARE(reread.name, original.name);
    QCOMPARE(reread.description, original.description);
    QCOMPARE(reread.enabled, original.enabled);
    QCOMPARE(reread.precedence, original.precedence);
    QCOMPARE(reread.nolog, original.nolog);
    QCOMPARE(reread.action, original.action);
    QCOMPARE(reread.duration, original.duration);
    QCOMPARE(reread.ruleOperator, original.ruleOperator);
}

void RuleJsonTest::writesCreatedTimeAsProtojsonString()
{
    Rule rule;
    rule.created = 1764460800;

    const QJsonObject written = QJsonDocument::fromJson(RuleJson::toJson(rule)).object();

    QCOMPARE(written.value(QLatin1String("created")).toString(), QStringLiteral("1764460800"));
}

QTEST_GUILESS_MAIN(RuleJsonTest)
#include "tst_rulejson.moc"
