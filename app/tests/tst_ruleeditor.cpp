#include "apps/appnames.h"
#include "rules/ruleeditor.h"
#include "rules/rulejson.h"
#include "rules/rulelistmodel.h"

#include <QJsonArray>
#include <QJsonObject>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class RuleEditorTest : public QObject
{
    Q_OBJECT

private slots:
    void init();
    void cleanup();
    void loadsEditableFieldsOfNamedRule();
    void refusesUnknownRule();
    void savesEditsAndKeepsEverythingElse();
    void savesNothingBeforeLoad();
    void editsDestinationAndDurationKeepingTheApp();
    void locksComplexRuleAndKeepsItsTree();
    void refusesToSaveInvalidMatch();
    void describesTheApp();
    void deletesTheLoadedRule();

private:
    QTemporaryDir m_emptyApplicationsDir;
    AppNames *m_names = nullptr;
    RuleListModel *m_rules = nullptr;
    RuleEditor *m_editor = nullptr;
};

namespace {

QJsonObject simpleMatch(QLatin1String operand, const QString &data)
{
    return {
        {QStringLiteral("type"), QStringLiteral("simple")},
        {QStringLiteral("operand"), operand},
        {QStringLiteral("data"), data},
    };
}

QJsonObject browserTrackerMatch()
{
    return {
        {QStringLiteral("type"), QStringLiteral("list")},
        {QStringLiteral("operand"), QStringLiteral("list")},
        {QStringLiteral("list"),
         QJsonArray{
             simpleMatch(QLatin1String("app.identity"), QStringLiteral("app:sailfish-browser")),
             simpleMatch(QLatin1String("dest.host"), QStringLiteral("plausible.io")),
         }},
    };
}

Rule trackerRule()
{
    Rule rule;
    rule.created = 1764460800;
    rule.name = QStringLiteral("allow-always-app-sailfish-browser-plausible.io");
    rule.description = QStringLiteral("answered prompt");
    rule.action = QStringLiteral("allow");
    rule.duration = QStringLiteral("always");
    rule.enabled = true;
    rule.ruleOperator = browserTrackerMatch();
    rule.appIdentity = QStringLiteral("app:sailfish-browser");
    rule.destination = QStringLiteral("plausible.io");
    return rule;
}

Rule savedRule(const QSignalSpy &saveRequested)
{
    const QByteArray json = saveRequested.first().first().toString().toUtf8();
    const auto rules = RuleJson::parseList("[" + json + "]");
    if (!rules || rules->size() != 1) {
        qFatal("saved rule is not valid JSON");
    }
    return rules->first();
}

}

void RuleEditorTest::init()
{
    m_names = new AppNames(m_emptyApplicationsDir.path());
    m_rules = new RuleListModel(*m_names);
    m_editor = new RuleEditor(*m_rules);
    m_rules->setRules({trackerRule()});
}

void RuleEditorTest::cleanup()
{
    delete m_editor;
    delete m_rules;
    delete m_names;
}

void RuleEditorTest::loadsEditableFieldsOfNamedRule()
{
    QVERIFY(m_editor->load(trackerRule().name));

    QCOMPARE(m_editor->name(), trackerRule().name);
    QCOMPARE(m_editor->property("duration").toString(), QStringLiteral("always"));
    QCOMPARE(m_editor->property("action").toString(), QStringLiteral("allow"));
    QCOMPARE(m_editor->property("description").toString(), QStringLiteral("answered prompt"));
    QCOMPARE(m_editor->property("enabled").toBool(), true);
    QCOMPARE(m_editor->property("precedence").toBool(), false);
    QCOMPARE(m_editor->property("nolog").toBool(), false);
}

void RuleEditorTest::refusesUnknownRule()
{
    const QSignalSpy loaded(m_editor, &RuleEditor::loaded);

    QVERIFY(!m_editor->load(QStringLiteral("deleted-meanwhile")));
    QCOMPARE(loaded.count(), 0);
}

void RuleEditorTest::savesEditsAndKeepsEverythingElse()
{
    const QSignalSpy saveRequested(m_editor, &RuleEditor::saveRequested);
    QVERIFY(m_editor->load(trackerRule().name));

    m_editor->setProperty("action", QStringLiteral("deny"));
    m_editor->setProperty("description", QStringLiteral("block tracker"));
    m_editor->setProperty("enabled", false);
    m_editor->setProperty("precedence", true);
    m_editor->setProperty("nolog", true);
    m_editor->save();

    QCOMPARE(saveRequested.count(), 1);
    const Rule saved = savedRule(saveRequested);
    QCOMPARE(saved.action, QStringLiteral("deny"));
    QCOMPARE(saved.description, QStringLiteral("block tracker"));
    QVERIFY(!saved.enabled);
    QVERIFY(saved.precedence);
    QVERIFY(saved.nolog);
    QCOMPARE(saved.name, trackerRule().name);
    QCOMPARE(saved.created, trackerRule().created);
    QCOMPARE(saved.duration, trackerRule().duration);
    QCOMPARE(saved.ruleOperator, browserTrackerMatch());
}

void RuleEditorTest::savesNothingBeforeLoad()
{
    const QSignalSpy saveRequested(m_editor, &RuleEditor::saveRequested);

    m_editor->save();

    QCOMPARE(saveRequested.count(), 0);
}

void RuleEditorTest::editsDestinationAndDurationKeepingTheApp()
{
    const QSignalSpy saveRequested(m_editor, &RuleEditor::saveRequested);
    QVERIFY(m_editor->load(trackerRule().name));
    QVERIFY(m_editor->matchEditable());

    m_editor->setProperty("host", QStringLiteral(" cdn.jolla.com "));
    m_editor->setProperty("port", QStringLiteral("443"));
    m_editor->setProperty("protocol", QStringLiteral("tcp"));
    m_editor->setProperty("duration", QStringLiteral("1h"));
    m_editor->save();

    QCOMPARE(saveRequested.count(), 1);
    const Rule saved = savedRule(saveRequested);
    QCOMPARE(saved.duration, QStringLiteral("1h"));
    const QJsonArray operators = saved.ruleOperator.value(QLatin1String("list")).toArray();
    QCOMPARE(operators.size(), 4);
    QCOMPARE(operators.at(0).toObject(), simpleMatch(QLatin1String("app.identity"), QStringLiteral("app:sailfish-browser")));
    QCOMPARE(operators.at(1).toObject(), simpleMatch(QLatin1String("dest.host"), QStringLiteral("cdn.jolla.com")));
    QCOMPARE(operators.at(2).toObject(), simpleMatch(QLatin1String("dest.port"), QStringLiteral("443")));
    QCOMPARE(operators.at(3).toObject(), simpleMatch(QLatin1String("protocol"), QStringLiteral("tcp")));
}

void RuleEditorTest::locksComplexRuleAndKeepsItsTree()
{
    Rule pattern = trackerRule();
    pattern.name = QStringLiteral("deny-trackers");
    pattern.ruleOperator = QJsonObject{
        {QStringLiteral("type"), QStringLiteral("regexp")},
        {QStringLiteral("operand"), QStringLiteral("dest.host")},
        {QStringLiteral("data"), QStringLiteral(R"(^(.*\.)?tracker\.example$)")},
    };
    m_rules->setRules({pattern});
    const QSignalSpy saveRequested(m_editor, &RuleEditor::saveRequested);
    QVERIFY(m_editor->load(pattern.name));

    QVERIFY(!m_editor->matchEditable());
    QVERIFY(m_editor->operatorSummary().contains(QStringLiteral("dest.host matches")));
    m_editor->setProperty("host", QStringLiteral("other.example"));
    m_editor->setProperty("action", QStringLiteral("reject"));
    m_editor->save();

    QCOMPARE(saveRequested.count(), 1);
    const Rule saved = savedRule(saveRequested);
    QCOMPARE(saved.action, QStringLiteral("reject"));
    QCOMPARE(saved.ruleOperator, pattern.ruleOperator);
}

void RuleEditorTest::refusesToSaveInvalidMatch()
{
    const QSignalSpy saveRequested(m_editor, &RuleEditor::saveRequested);
    QVERIFY(m_editor->load(trackerRule().name));

    m_editor->setProperty("port", QStringLiteral("70000"));
    m_editor->save();

    QVERIFY(!m_editor->problem().isEmpty());
    QCOMPARE(saveRequested.count(), 0);
}

void RuleEditorTest::describesTheApp()
{
    QVERIFY(m_editor->load(trackerRule().name));

    QCOMPARE(m_editor->appIdentity(), QStringLiteral("app:sailfish-browser"));
    QCOMPARE(m_editor->appState(), QStringLiteral("Verified sandboxed app"));
}

void RuleEditorTest::deletesTheLoadedRule()
{
    const QSignalSpy deleteRequested(m_editor, &RuleEditor::deleteRequested);

    m_editor->remove();
    QCOMPARE(deleteRequested.count(), 0);

    QVERIFY(m_editor->load(trackerRule().name));
    m_editor->remove();

    QCOMPARE(deleteRequested.count(), 1);
    QCOMPARE(deleteRequested.first().first().toString(), trackerRule().name);
}

QTEST_GUILESS_MAIN(RuleEditorTest)
#include "tst_ruleeditor.moc"
