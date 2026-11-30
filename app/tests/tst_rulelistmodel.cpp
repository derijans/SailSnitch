#include "apps/appnames.h"
#include "rules/rulelistmodel.h"

#include <QJsonObject>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class RuleListModelTest : public QObject
{
    Q_OBJECT

private slots:
    void exposesRuleFieldsByRoleName();
    void namesAppOfEachRule();
    void leavesAppNameEmptyForDestinationOnlyRule();
    void removesOnlyDeletedRuleWithoutReset();
    void updatesChangedRuleInPlace();
    void appendsNewRuleAndKeepsOthers();
    void reportsCountChangeOnlyWhenCountChanges();
    void returnsNothingForRowOutOfRange();
    void findsFullRuleByName();
    void findsNothingForUnknownName();
    void showsExpiryOfTimedRule();

private:
    QTemporaryDir m_emptyApplicationsDir;
};

namespace {

Rule curlRule()
{
    Rule rule;
    rule.name = QStringLiteral("allow-always-exe--usr-bin-curl-example.org");
    rule.description = QStringLiteral("answered prompt");
    rule.action = QStringLiteral("allow");
    rule.duration = QStringLiteral("always");
    rule.enabled = true;
    rule.appIdentity = QStringLiteral("exe:/usr/bin/curl");
    rule.destination = QStringLiteral("example.org");
    return rule;
}

Rule localhostRule()
{
    Rule rule;
    rule.name = QStringLiteral("000-allow-localhost");
    rule.destination = QStringLiteral("127.0.0.1");
    return rule;
}

QVariant roleValue(const QAbstractItemModel &model, int row, const QByteArray &roleName)
{
    return model.index(row, 0).data(model.roleNames().key(roleName));
}

}

void RuleListModelTest::exposesRuleFieldsByRoleName()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule()});

    QCOMPARE(roleValue(model, 0, "name").toString(), curlRule().name);
    QCOMPARE(roleValue(model, 0, "description").toString(), QStringLiteral("answered prompt"));
    QCOMPARE(roleValue(model, 0, "action").toString(), QStringLiteral("allow"));
    QCOMPARE(roleValue(model, 0, "duration").toString(), QStringLiteral("always"));
    QCOMPARE(roleValue(model, 0, "enabled").toBool(), true);
    QCOMPARE(roleValue(model, 0, "appIdentity").toString(), QStringLiteral("exe:/usr/bin/curl"));
    QCOMPARE(roleValue(model, 0, "destination").toString(), QStringLiteral("example.org"));
}

void RuleListModelTest::namesAppOfEachRule()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule()});

    QCOMPARE(roleValue(model, 0, "appName").toString(), QStringLiteral("curl"));
}

void RuleListModelTest::leavesAppNameEmptyForDestinationOnlyRule()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({localhostRule()});

    QVERIFY(roleValue(model, 0, "appName").toString().isEmpty());
}

void RuleListModelTest::removesOnlyDeletedRuleWithoutReset()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule(), localhostRule()});
    const QSignalSpy reset(&model, &QAbstractItemModel::modelReset);
    const QSignalSpy removed(&model, &QAbstractItemModel::rowsRemoved);
    const QSignalSpy inserted(&model, &QAbstractItemModel::rowsInserted);

    model.setRules({localhostRule()});

    QCOMPARE(reset.count(), 0);
    QCOMPARE(inserted.count(), 0);
    QCOMPARE(removed.count(), 1);
    QCOMPARE(removed.first().at(1).toInt(), 0);
    QCOMPARE(model.rowCount(), 1);
    QCOMPARE(roleValue(model, 0, "name").toString(), QStringLiteral("000-allow-localhost"));
}

void RuleListModelTest::updatesChangedRuleInPlace()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule(), localhostRule()});
    Rule denied = curlRule();
    denied.action = QStringLiteral("deny");
    const QSignalSpy changed(&model, &QAbstractItemModel::dataChanged);
    const QSignalSpy removed(&model, &QAbstractItemModel::rowsRemoved);

    model.setRules({localhostRule(), denied});

    QCOMPARE(removed.count(), 0);
    QCOMPARE(changed.count(), 1);
    QCOMPARE(changed.first().first().toModelIndex().row(), 0);
    QCOMPARE(roleValue(model, 0, "action").toString(), QStringLiteral("deny"));
}

void RuleListModelTest::appendsNewRuleAndKeepsOthers()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({localhostRule()});
    const QSignalSpy inserted(&model, &QAbstractItemModel::rowsInserted);
    const QSignalSpy changed(&model, &QAbstractItemModel::dataChanged);

    model.setRules({curlRule(), localhostRule()});

    QCOMPARE(inserted.count(), 1);
    QCOMPARE(inserted.first().at(1).toInt(), 1);
    QCOMPARE(changed.count(), 0);
    QCOMPARE(roleValue(model, 0, "name").toString(), QStringLiteral("000-allow-localhost"));
}

void RuleListModelTest::reportsCountChangeOnlyWhenCountChanges()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    const QSignalSpy countChanged(&model, &RuleListModel::countChanged);

    model.setRules({curlRule()});
    model.setRules({localhostRule()});

    QCOMPARE(countChanged.count(), 1);
    QCOMPARE(model.count(), 1);
}

void RuleListModelTest::returnsNothingForRowOutOfRange()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule()});

    QVERIFY(!model.data(model.index(1, 0), RuleListModel::NameRole).isValid());
}

void RuleListModelTest::findsFullRuleByName()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    Rule important = curlRule();
    important.precedence = true;
    important.ruleOperator = QJsonObject{{QStringLiteral("operand"), QStringLiteral("app.identity")}};
    model.setRules({localhostRule(), important});

    const Rule found = model.find(important.name).value_or(Rule());

    QCOMPARE(found.name, important.name);
    QVERIFY(found.precedence);
    QCOMPARE(found.ruleOperator, important.ruleOperator);
}

void RuleListModelTest::findsNothingForUnknownName()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule()});

    QVERIFY(!model.find(QStringLiteral("deleted-rule")).has_value());
}

void RuleListModelTest::showsExpiryOfTimedRule()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    Rule timed = curlRule();
    timed.duration = QStringLiteral("30s");
    timed.created = 1764500000;
    model.setRules({timed, localhostRule()});

    QCOMPARE(roleValue(model, 0, "expiresAt").toDateTime().toMSecsSinceEpoch(), Q_INT64_C(1764500030000));
    QVERIFY(!roleValue(model, 1, "expiresAt").toDateTime().isValid());
}

QTEST_GUILESS_MAIN(RuleListModelTest)
#include "tst_rulelistmodel.moc"
