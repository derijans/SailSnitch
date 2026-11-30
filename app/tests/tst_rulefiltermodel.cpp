#include "apps/appnames.h"
#include "rules/rulefiltermodel.h"
#include "rules/rulelistmodel.h"

#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class RuleFilterModelTest : public QObject
{
    Q_OBJECT

private slots:
    void init();
    void cleanup();
    void showsAllRulesWithoutSearch();
    void findsRuleByName();
    void findsRuleByAppNameIgnoringCase();
    void findsRuleByDestination();
    void hidesEverythingWithoutMatch();
    void ignoresSurroundingWhitespace();
    void restoresAllRulesWhenSearchIsCleared();
    void groupsRulesByAppWithAnyAppRulesLast();
    void ordersAppGroupsIgnoringCase();
    void keepsSortOrderAfterReload();

private:
    [[nodiscard]] QStringList visibleNames() const;

    QTemporaryDir m_emptyApplicationsDir;
    AppNames *m_names = nullptr;
    RuleListModel *m_rules = nullptr;
    RuleFilterModel *m_filter = nullptr;
};

namespace {

Rule makeRule(const QString &name, const QString &appIdentity, const QString &destination)
{
    Rule rule;
    rule.name = name;
    rule.appIdentity = appIdentity;
    rule.destination = destination;
    return rule;
}

}

void RuleFilterModelTest::init()
{
    m_names = new AppNames(m_emptyApplicationsDir.path());
    m_rules = new RuleListModel(*m_names);
    m_filter = new RuleFilterModel;
    m_filter->setSourceModel(m_rules);
    m_rules->setRules({
        makeRule(QStringLiteral("000-allow-localhost"), QString(), QStringLiteral("127.0.0.1")),
        makeRule(QStringLiteral("allow-curl"), QStringLiteral("exe:/usr/bin/curl"), QStringLiteral("example.org")),
        makeRule(QStringLiteral("deny-tracker"), QStringLiteral("app:sailfish-browser"), QStringLiteral("plausible.io")),
    });
}

void RuleFilterModelTest::cleanup()
{
    delete m_filter;
    delete m_rules;
    delete m_names;
}

QStringList RuleFilterModelTest::visibleNames() const
{
    QStringList names;
    for (int row = 0; row < m_filter->rowCount(); ++row) {
        names.append(m_filter->index(row, 0).data(RuleListModel::NameRole).toString());
    }
    return names;
}

void RuleFilterModelTest::showsAllRulesWithoutSearch()
{
    QCOMPARE(m_filter->rowCount(), 3);
}

void RuleFilterModelTest::findsRuleByName()
{
    m_filter->setSearchText(QStringLiteral("localhost"));

    QCOMPARE(visibleNames(), QStringList{QStringLiteral("000-allow-localhost")});
}

void RuleFilterModelTest::findsRuleByAppNameIgnoringCase()
{
    m_filter->setSearchText(QStringLiteral("CURL"));

    QCOMPARE(visibleNames(), QStringList{QStringLiteral("allow-curl")});
}

void RuleFilterModelTest::findsRuleByDestination()
{
    m_filter->setSearchText(QStringLiteral("plausible"));

    QCOMPARE(visibleNames(), QStringList{QStringLiteral("deny-tracker")});
}

void RuleFilterModelTest::hidesEverythingWithoutMatch()
{
    m_filter->setSearchText(QStringLiteral("nothing-matches"));

    QCOMPARE(m_filter->rowCount(), 0);
}

void RuleFilterModelTest::ignoresSurroundingWhitespace()
{
    const QSignalSpy searchChanged(m_filter, &RuleFilterModel::searchTextChanged);

    m_filter->setSearchText(QStringLiteral("  example.org "));
    m_filter->setSearchText(QStringLiteral("example.org"));

    QCOMPARE(visibleNames(), QStringList{QStringLiteral("allow-curl")});
    QCOMPARE(searchChanged.count(), 1);
}

void RuleFilterModelTest::restoresAllRulesWhenSearchIsCleared()
{
    m_filter->setSearchText(QStringLiteral("curl"));
    m_filter->setSearchText(QString());

    QCOMPARE(m_filter->rowCount(), 3);
}

void RuleFilterModelTest::groupsRulesByAppWithAnyAppRulesLast()
{
    m_rules->setRules({
        makeRule(QStringLiteral("000-allow-localhost"), QString(), QStringLiteral("127.0.0.1")),
        makeRule(QStringLiteral("deny-tracker"), QStringLiteral("app:sailfish-browser"), QStringLiteral("plausible.io")),
        makeRule(QStringLiteral("allow-curl"), QStringLiteral("exe:/usr/bin/curl"), QStringLiteral("example.org")),
        makeRule(QStringLiteral("allow-jolla"), QStringLiteral("app:sailfish-browser"), QStringLiteral("jolla.com")),
    });

    QCOMPARE(visibleNames(), (QStringList{
                                 QStringLiteral("allow-curl"),
                                 QStringLiteral("allow-jolla"),
                                 QStringLiteral("deny-tracker"),
                                 QStringLiteral("000-allow-localhost"),
                             }));
}

void RuleFilterModelTest::ordersAppGroupsIgnoringCase()
{
    m_rules->setRules({
        makeRule(QStringLiteral("zeta-rule"), QStringLiteral("exe:/usr/bin/Zeta"), QString()),
        makeRule(QStringLiteral("alpha-rule"), QStringLiteral("exe:/usr/bin/alpha"), QString()),
    });

    QCOMPARE(visibleNames(), (QStringList{QStringLiteral("alpha-rule"), QStringLiteral("zeta-rule")}));
}

void RuleFilterModelTest::keepsSortOrderAfterReload()
{
    m_rules->setRules({
        makeRule(QStringLiteral("b-rule"), QStringLiteral("exe:/usr/bin/b"), QString()),
        makeRule(QStringLiteral("a-rule"), QStringLiteral("exe:/usr/bin/a"), QString()),
    });
    m_rules->setRules({
        makeRule(QStringLiteral("d-rule"), QStringLiteral("exe:/usr/bin/d"), QString()),
        makeRule(QStringLiteral("c-rule"), QStringLiteral("exe:/usr/bin/c"), QString()),
    });

    QCOMPARE(visibleNames(), (QStringList{QStringLiteral("c-rule"), QStringLiteral("d-rule")}));
}

QTEST_GUILESS_MAIN(RuleFilterModelTest)
#include "tst_rulefiltermodel.moc"
