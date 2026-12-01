#include "apps/appicons.h"
#include "apps/appnames.h"
#include "questions/promptchoices.h"
#include "questions/questionqueue.h"
#include "terms/ruleterms.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class PromptChoicesTest : public QObject
{
    Q_OBJECT

private slots:
    void init();
    void cleanup();
    void defaultsToDenyFor12HoursForThisApp();
    void offersOpenSnitchTargetsForTheQuestion();
    void offersEachParentDomainWithTwoLabels();
    void marksTargetsThatCoverAllApps();
    void processSelectionAllowsOnlyShortDurations();
    void asksToConfirmAllowingAllAppsForever();
    void sendsCheckedFieldsExceptTheTarget();
    void offersChecksumOnlyWhenTheDaemonSendsOne();
    void ignoresUnknownChoices();
    void resetsSelectionOnlyForANewQuestion();
    void answersNothingWithoutQuestion();
    void startsFromTheSavedDefaults();
    void fallsBackToThisAppWithoutTheDefaultTarget();
    void appliesNewDefaultsFromTheNextQuestion();

private:
    void ask(const QString &token, const QuestionDetails &details);
    [[nodiscard]] QJsonObject answered();
    [[nodiscard]] int targetIndexOf(const QString &textPart) const;
    [[nodiscard]] QStringList enabledDurations() const;

    QTemporaryDir m_applicationsDir;
    AppNames *m_names = nullptr;
    AppIcons *m_icons = nullptr;
    RuleTerms *m_terms = nullptr;
    QuestionQueue *m_queue = nullptr;
    PromptChoices *m_choices = nullptr;
};

namespace {

QuestionDetails browserQuestion()
{
    QuestionDetails details;
    Connection &connection = details.connection;
    connection.protocol = QStringLiteral("tcp");
    connection.destinationHost = QStringLiteral("cdn.jolla.com");
    connection.destinationIp = QStringLiteral("192.0.2.10");
    connection.destinationPort = 443;
    connection.userId = 100000;
    connection.processId = 777;
    connection.appIdentity = QStringLiteral("app:sailfish-browser");
    connection.appVerified = true;
    connection.processArgs = QStringList{QStringLiteral("/usr/bin/sailfish-browser")};
    return details;
}

QStringList keysOf(const QVariantList &entries, const QString &key)
{
    QStringList keys;
    for (const QVariant &entry : entries) {
        keys.append(entry.toMap().value(key).toString());
    }
    return keys;
}

}

void PromptChoicesTest::init()
{
    m_names = new AppNames(m_applicationsDir.path());
    m_icons = new AppIcons(m_applicationsDir.path(), m_applicationsDir.path());
    m_terms = new RuleTerms;
    m_queue = new QuestionQueue(*m_names, *m_icons);
    m_choices = new PromptChoices(*m_queue, *m_terms);
    connect(m_queue, &QuestionQueue::currentChanged, m_choices, &PromptChoices::showCurrentQuestion);
}

void PromptChoicesTest::cleanup()
{
    delete m_choices;
    delete m_queue;
    delete m_terms;
    delete m_icons;
    delete m_names;
}

void PromptChoicesTest::ask(const QString &token, const QuestionDetails &details)
{
    m_queue->add(token, details);
}

QJsonObject PromptChoicesTest::answered()
{
    QSignalSpy answerRequested(m_choices, &PromptChoices::answerRequested);
    m_choices->answer();
    if (answerRequested.count() != 1) {
        return {};
    }
    return QJsonDocument::fromJson(answerRequested.first().at(1).toString().toUtf8()).object();
}

int PromptChoicesTest::targetIndexOf(const QString &textPart) const
{
    const QStringList texts = keysOf(m_choices->targets(), QStringLiteral("text"));
    for (int index = 0; index < texts.size(); ++index) {
        if (texts.at(index).contains(textPart)) {
            return index;
        }
    }
    return -1;
}

QStringList PromptChoicesTest::enabledDurations() const
{
    QStringList enabled;
    for (const QVariant &duration : m_choices->durations()) {
        if (duration.toMap().value(QStringLiteral("enabled")).toBool()) {
            enabled.append(duration.toMap().value(QStringLiteral("key")).toString());
        }
    }
    return enabled;
}

void PromptChoicesTest::defaultsToDenyFor12HoursForThisApp()
{
    ask(QStringLiteral("t1"), browserQuestion());

    const QJsonObject answer = answered();

    QCOMPARE(answer.value(QLatin1String("action")).toString(), QStringLiteral("deny"));
    QCOMPARE(answer.value(QLatin1String("duration")).toString(), QStringLiteral("12h"));
    QCOMPARE(answer.value(QLatin1String("target")).toString(), QStringLiteral("app"));
    QVERIFY(!answer.contains(QLatin1String("domain")));
    QVERIFY(!answer.contains(QLatin1String("alsoMatch")));
}

void PromptChoicesTest::offersOpenSnitchTargetsForTheQuestion()
{
    ask(QStringLiteral("t1"), browserQuestion());
    const QStringList expectedTargets{
        QStringLiteral("app"),       QStringLiteral("command"), QStringLiteral("dest.host"),
        QStringLiteral("domain"),    QStringLiteral("domain"),  QStringLiteral("dest.ip"),
        QStringLiteral("dest.port"), QStringLiteral("user.id"), QStringLiteral("process.id"),
    };

    QStringList answeredTargets;
    for (int index = 0; index < m_choices->targets().size(); ++index) {
        m_choices->setTargetIndex(index);
        answeredTargets.append(answered().value(QLatin1String("target")).toString());
    }

    QCOMPARE(answeredTargets, expectedTargets);
}

void PromptChoicesTest::offersEachParentDomainWithTwoLabels()
{
    ask(QStringLiteral("t1"), browserQuestion());

    m_choices->setTargetIndex(targetIndexOf(QStringLiteral("*.cdn.jolla.com")));
    QCOMPARE(answered().value(QLatin1String("domain")).toString(), QStringLiteral("cdn.jolla.com"));
    m_choices->setTargetIndex(targetIndexOf(QStringLiteral("*.jolla.com")));
    QCOMPARE(answered().value(QLatin1String("domain")).toString(), QStringLiteral("jolla.com"));
    QCOMPARE(targetIndexOf(QStringLiteral("*.com")), -1);
}

void PromptChoicesTest::marksTargetsThatCoverAllApps()
{
    ask(QStringLiteral("t1"), browserQuestion());
    const QStringList coverage = keysOf(m_choices->targets(), QStringLiteral("coversAllApps"));

    QCOMPARE(coverage, (QStringList{QStringLiteral("false"), QStringLiteral("false"), QStringLiteral("true"),
                                    QStringLiteral("true"), QStringLiteral("true"), QStringLiteral("true"),
                                    QStringLiteral("true"), QStringLiteral("true"), QStringLiteral("false")}));

    QuestionDetails unverified = browserQuestion();
    unverified.connection.appVerified = false;
    unverified.connection.appIdentity = QStringLiteral("exe:/usr/bin/curl");
    m_queue->remove(QStringLiteral("t1"));
    ask(QStringLiteral("t2"), unverified);
    m_choices->setTargetIndex(targetIndexOf(QStringLiteral("command line")));
    QVERIFY(m_choices->coversAllApps());
}

void PromptChoicesTest::processSelectionAllowsOnlyShortDurations()
{
    ask(QStringLiteral("t1"), browserQuestion());
    m_choices->setDuration(QStringLiteral("always"));

    m_choices->setTargetIndex(targetIndexOf(QStringLiteral("Process id")));

    QCOMPARE(m_choices->duration(), QStringLiteral("once"));
    QVERIFY(!enabledDurations().contains(QStringLiteral("always")));
    QVERIFY(!enabledDurations().contains(QStringLiteral("until restart")));
    QVERIFY(enabledDurations().contains(QStringLiteral("30s")));
    m_choices->setDuration(QStringLiteral("until restart"));
    QCOMPARE(m_choices->duration(), QStringLiteral("once"));

    m_choices->setTargetIndex(0);
    m_choices->setFieldChecked(QStringLiteral("process.id"), true);
    QVERIFY(!enabledDurations().contains(QStringLiteral("always")));
    m_choices->setFieldChecked(QStringLiteral("process.id"), false);
    QVERIFY(enabledDurations().contains(QStringLiteral("always")));
}

void PromptChoicesTest::asksToConfirmAllowingAllAppsForever()
{
    ask(QStringLiteral("t1"), browserQuestion());
    m_choices->setAction(QStringLiteral("allow"));
    m_choices->setDuration(QStringLiteral("always"));
    QVERIFY(!m_choices->needsConfirmation());

    m_choices->setTargetIndex(targetIndexOf(QStringLiteral("host cdn.jolla.com")));

    QVERIFY(m_choices->coversAllApps());
    QVERIFY(m_choices->needsConfirmation());
    m_choices->setDuration(QStringLiteral("1h"));
    QVERIFY(!m_choices->needsConfirmation());
}

void PromptChoicesTest::sendsCheckedFieldsExceptTheTarget()
{
    ask(QStringLiteral("t1"), browserQuestion());
    m_choices->setFieldChecked(QStringLiteral("dest.port"), true);
    m_choices->setFieldChecked(QStringLiteral("user.id"), true);

    QCOMPARE(answered().value(QLatin1String("alsoMatch")).toArray(),
             (QJsonArray{QStringLiteral("dest.port"), QStringLiteral("user.id")}));

    m_choices->setTargetIndex(targetIndexOf(QStringLiteral("port 443")));
    QCOMPARE(answered().value(QLatin1String("alsoMatch")).toArray(), QJsonArray{QStringLiteral("user.id")});
}

void PromptChoicesTest::offersChecksumOnlyWhenTheDaemonSendsOne()
{
    ask(QStringLiteral("t1"), browserQuestion());
    QVERIFY(!keysOf(m_choices->fields(), QStringLiteral("key")).contains(QStringLiteral("process.hash.md5")));

    QuestionDetails withChecksum = browserQuestion();
    withChecksum.connection.hasChecksum = true;
    ask(QStringLiteral("t2"), withChecksum);
    m_queue->remove(QStringLiteral("t1"));

    QVERIFY(keysOf(m_choices->fields(), QStringLiteral("key")).contains(QStringLiteral("process.hash.md5")));
}

void PromptChoicesTest::ignoresUnknownChoices()
{
    ask(QStringLiteral("t1"), browserQuestion());

    m_choices->setAction(QStringLiteral("drop"));
    m_choices->setDuration(QStringLiteral("forever"));
    m_choices->setTargetIndex(99);
    m_choices->setFieldChecked(QStringLiteral("process.path"), true);

    QCOMPARE(m_choices->action(), QStringLiteral("deny"));
    QCOMPARE(m_choices->duration(), QStringLiteral("12h"));
    QCOMPARE(m_choices->targetIndex(), 0);
    QVERIFY(m_choices->checkedFields().isEmpty());
}

void PromptChoicesTest::resetsSelectionOnlyForANewQuestion()
{
    ask(QStringLiteral("t1"), browserQuestion());
    m_choices->setAction(QStringLiteral("allow"));

    ask(QStringLiteral("t1"), browserQuestion());
    QCOMPARE(m_choices->action(), QStringLiteral("allow"));

    ask(QStringLiteral("t2"), browserQuestion());
    m_queue->remove(QStringLiteral("t1"));
    QCOMPARE(m_choices->action(), QStringLiteral("deny"));
}

void PromptChoicesTest::answersNothingWithoutQuestion()
{
    const QSignalSpy answerRequested(m_choices, &PromptChoices::answerRequested);

    m_choices->answer();

    QCOMPARE(answerRequested.count(), 0);
}

void PromptChoicesTest::startsFromTheSavedDefaults()
{
    m_choices->setDefaults({QStringLiteral("allow"), QStringLiteral("15m"), QStringLiteral("dest.ip"),
                            {QStringLiteral("dest.port"), QStringLiteral("process.hash.md5")}});
    ask(QStringLiteral("t1"), browserQuestion());

    const QJsonObject answer = answered();

    QCOMPARE(answer.value(QLatin1String("action")).toString(), QStringLiteral("allow"));
    QCOMPARE(answer.value(QLatin1String("duration")).toString(), QStringLiteral("15m"));
    QCOMPARE(answer.value(QLatin1String("target")).toString(), QStringLiteral("dest.ip"));
    QCOMPARE(answer.value(QLatin1String("alsoMatch")).toArray(), QJsonArray{QStringLiteral("dest.port")});
}

void PromptChoicesTest::fallsBackToThisAppWithoutTheDefaultTarget()
{
    m_choices->setDefaults({QStringLiteral("reject"), QStringLiteral("always"), QStringLiteral("dest.host"),
                            {QStringLiteral("dest.host"), QStringLiteral("user.id")}});
    QuestionDetails withoutHost = browserQuestion();
    withoutHost.connection.destinationHost.clear();
    ask(QStringLiteral("t1"), withoutHost);

    const QJsonObject answer = answered();

    QCOMPARE(answer.value(QLatin1String("target")).toString(), QStringLiteral("app"));
    QCOMPARE(answer.value(QLatin1String("duration")).toString(), QStringLiteral("always"));
    QCOMPARE(answer.value(QLatin1String("alsoMatch")).toArray(), QJsonArray{QStringLiteral("user.id")});
}

void PromptChoicesTest::appliesNewDefaultsFromTheNextQuestion()
{
    ask(QStringLiteral("t1"), browserQuestion());
    m_choices->setDefaults({QStringLiteral("allow"), QStringLiteral("once"), QStringLiteral("app"), {}});
    QCOMPARE(m_choices->action(), QStringLiteral("deny"));

    ask(QStringLiteral("t2"), browserQuestion());
    m_queue->remove(QStringLiteral("t1"));

    QCOMPARE(m_choices->action(), QStringLiteral("allow"));
}

QTEST_GUILESS_MAIN(PromptChoicesTest)
#include "tst_promptchoices.moc"
