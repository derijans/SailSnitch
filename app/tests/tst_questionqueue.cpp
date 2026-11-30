#include "apps/appicons.h"
#include "apps/appnames.h"
#include "questions/questionqueue.h"

#include <QDir>
#include <QFile>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class QuestionQueueTest : public QObject
{
    Q_OBJECT

private slots:
    void init();
    void cleanup();
    void startsEmpty();
    void showsConnectionWithAppNameIconAndDeadline();
    void asksToPresentEveryReceivedQuestion();
    void keepsOneEntryPerToken();
    void showsQuestionsInArrivalOrder();
    void ignoresRemovalOfUnknownToken();
    void dropsQuestionAtItsDeadline();
    void keepsQuestionWithoutDeadline();

private:
    [[nodiscard]] QString currentValue(const QString &key) const;

    QTemporaryDir m_applicationsDir;
    AppNames *m_names = nullptr;
    AppIcons *m_icons = nullptr;
    QuestionQueue *m_queue = nullptr;
};

namespace {

constexpr int secondsUntilBrowserDeadline = 3600;
constexpr int shortDeadlineMs = 50;

QuestionDetails browserQuestion()
{
    QuestionDetails details;
    details.deadline = QDateTime::currentDateTime().addSecs(secondsUntilBrowserDeadline);
    details.connection.protocol = QStringLiteral("tcp");
    details.connection.destinationHost = QStringLiteral("jolla.com");
    details.connection.destinationIp = QStringLiteral("192.0.2.10");
    details.connection.destinationPort = 443;
    details.connection.appIdentity = QStringLiteral("app:sailfish-browser");
    details.connection.appVerified = true;
    details.connection.processArgs = QStringList{QStringLiteral("/usr/bin/sailfish-browser"), QStringLiteral("-p")};
    return details;
}

QuestionDetails curlQuestion()
{
    QuestionDetails details;
    details.connection.protocol = QStringLiteral("tcp");
    details.connection.destinationIp = QStringLiteral("192.0.2.20");
    details.connection.destinationPort = 80;
    details.connection.appIdentity = QStringLiteral("exe:/usr/bin/curl");
    return details;
}

}

void QuestionQueueTest::init()
{
    QVERIFY(m_applicationsDir.isValid());
    QFile desktopFile(QDir(m_applicationsDir.path()).filePath(QStringLiteral("sailfish-browser.desktop")));
    QVERIFY(desktopFile.open(QIODevice::WriteOnly));
    desktopFile.write("[Desktop Entry]\nName=Browser\nIcon=icon-launcher-browser\n");
    desktopFile.close();
    m_names = new AppNames(m_applicationsDir.path());
    m_icons = new AppIcons(m_applicationsDir.path(), m_applicationsDir.path());
    m_queue = new QuestionQueue(*m_names, *m_icons);
}

void QuestionQueueTest::cleanup()
{
    delete m_queue;
    delete m_icons;
    delete m_names;
}

QString QuestionQueueTest::currentValue(const QString &key) const
{
    return m_queue->current().value(key).toString();
}

void QuestionQueueTest::startsEmpty()
{
    QVERIFY(!m_queue->hasQuestion());
    QVERIFY(m_queue->current().isEmpty());
    QVERIFY(!m_queue->currentQuestion().has_value());
    QCOMPARE(m_queue->waitingCount(), 0);
}

void QuestionQueueTest::showsConnectionWithAppNameIconAndDeadline()
{
    const QuestionDetails question = browserQuestion();
    m_queue->add(QStringLiteral("t1"), question);

    QVERIFY(m_queue->hasQuestion());
    QCOMPARE(currentValue(QStringLiteral("token")), QStringLiteral("t1"));
    QCOMPARE(currentValue(QStringLiteral("appName")), QStringLiteral("Browser"));
    QCOMPARE(currentValue(QStringLiteral("appIcon")), QStringLiteral("image://theme/icon-launcher-browser"));
    QCOMPARE(currentValue(QStringLiteral("destinationHost")), QStringLiteral("jolla.com"));
    QCOMPARE(currentValue(QStringLiteral("commandLine")), QStringLiteral("/usr/bin/sailfish-browser -p"));
    QCOMPARE(m_queue->current().value(QStringLiteral("deadline")).toDateTime(), question.deadline);
    QCOMPARE(m_queue->currentQuestion().value_or(OpenQuestion()).appName, QStringLiteral("Browser"));
}

void QuestionQueueTest::asksToPresentEveryReceivedQuestion()
{
    const QSignalSpy presentRequested(m_queue, &QuestionQueue::presentRequested);

    m_queue->add(QStringLiteral("t1"), browserQuestion());
    m_queue->add(QStringLiteral("t1"), browserQuestion());

    QCOMPARE(presentRequested.count(), 2);
}

void QuestionQueueTest::keepsOneEntryPerToken()
{
    m_queue->add(QStringLiteral("t1"), browserQuestion());
    m_queue->add(QStringLiteral("t1"), browserQuestion());
    m_queue->remove(QStringLiteral("t1"));

    QVERIFY(!m_queue->hasQuestion());
}

void QuestionQueueTest::showsQuestionsInArrivalOrder()
{
    m_queue->add(QStringLiteral("t1"), browserQuestion());
    m_queue->add(QStringLiteral("t2"), curlQuestion());

    QCOMPARE(m_queue->waitingCount(), 1);
    QCOMPARE(currentValue(QStringLiteral("token")), QStringLiteral("t1"));

    const QSignalSpy currentChanged(m_queue, &QuestionQueue::currentChanged);
    m_queue->remove(QStringLiteral("t1"));

    QCOMPARE(currentChanged.count(), 1);
    QCOMPARE(currentValue(QStringLiteral("token")), QStringLiteral("t2"));
    QCOMPARE(currentValue(QStringLiteral("appName")), QStringLiteral("curl"));
    QCOMPARE(m_queue->waitingCount(), 0);
}

void QuestionQueueTest::ignoresRemovalOfUnknownToken()
{
    m_queue->add(QStringLiteral("t1"), browserQuestion());
    const QSignalSpy currentChanged(m_queue, &QuestionQueue::currentChanged);

    m_queue->remove(QStringLiteral("other"));

    QCOMPARE(currentChanged.count(), 0);
    QVERIFY(m_queue->hasQuestion());
}

void QuestionQueueTest::dropsQuestionAtItsDeadline()
{
    QuestionDetails expiring = browserQuestion();
    expiring.deadline = QDateTime::currentDateTime().addMSecs(shortDeadlineMs);
    m_queue->add(QStringLiteral("t1"), expiring);
    m_queue->add(QStringLiteral("t2"), browserQuestion());

    QVERIFY(m_queue->hasQuestion());
    QTRY_COMPARE(currentValue(QStringLiteral("token")), QStringLiteral("t2"));
    QCOMPARE(m_queue->waitingCount(), 0);
}

void QuestionQueueTest::keepsQuestionWithoutDeadline()
{
    m_queue->add(QStringLiteral("t1"), curlQuestion());

    QTest::qWait(shortDeadlineMs * 2);

    QVERIFY(m_queue->hasQuestion());
}

QTEST_GUILESS_MAIN(QuestionQueueTest)
#include "tst_questionqueue.moc"
