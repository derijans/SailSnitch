#include "apps/appnames.h"
#include "rules/rulelistmodel.h"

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
    void replacesRulesOnReload();
    void reportsCountChangeOnlyWhenCountChanges();
    void returnsNothingForRowOutOfRange();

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

void RuleListModelTest::replacesRulesOnReload()
{
    AppNames names(m_emptyApplicationsDir.path());
    RuleListModel model(names);
    model.setRules({curlRule(), localhostRule()});
    const QSignalSpy reset(&model, &QAbstractItemModel::modelReset);

    model.setRules({localhostRule()});

    QCOMPARE(reset.count(), 1);
    QCOMPARE(model.rowCount(), 1);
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

QTEST_GUILESS_MAIN(RuleListModelTest)
#include "tst_rulelistmodel.moc"
