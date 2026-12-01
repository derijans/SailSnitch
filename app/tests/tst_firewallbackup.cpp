#include "setup/chaindifferencemodel.h"
#include "setup/firewallbackupstatus.h"
#include "setup/firewallreport.h"
#include "setup/setupprogress.h"

#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class FirewallBackupTest : public QObject
{
    Q_OBJECT

private slots:
    void readsTheDaemonReport();
    void readsAReportWithoutBackup();
    void refusesReportsWithoutInterceptionState_data();
    void refusesReportsWithoutInterceptionState();
    void describesEachKindOfDifference();
    void hidesChainNamesTheDaemonHid();
    void restoreNeedsABackupAndSailSnitchRemoved();
    void requestsWaitForTheRunningOne();
    void missingAgentAsksForARestart();
    void problemsKeepTheLastReport();
    void setupProgressPersists();
};

namespace {

const QByteArray reportJson = R"({
    "backup": {"savedUtc": "2026-12-01T09:30:00Z", "osVersion": "5.2.0.22"},
    "intercepting": false,
    "sailSnitchEntries": 0,
    "families": [
        {"family": "ipv4", "live": {"chains": 10, "rules": 21}, "saved": {"chains": 10, "rules": 19},
         "differences": [
            {"table": "filter", "chain": "connman-INPUT", "nameHidden": false,
             "saved": {"rules": 14}, "live": {"rules": 16}},
            {"table": "filter", "chain": "INPUT", "nameHidden": false,
             "saved": {"policy": "DROP", "rules": 1}, "live": {"policy": "ACCEPT", "rules": 1}}
         ]},
        {"family": "ipv6", "live": {"chains": 11, "rules": 22}, "saved": {"chains": 11, "rules": 22},
         "differences": [
            {"table": "mangle", "chain": "connman-PREROUTING", "nameHidden": false, "saved": {"rules": 1}, "live": null},
            {"table": "filter", "chain": "", "nameHidden": true, "saved": null, "live": {"rules": 2}}
         ]}
    ]
})";

FirewallReport parsedReport(const QByteArray &json = reportJson)
{
    const auto report = FirewallReportJson::parse(json);
    if (!report) {
        qFatal("The test report does not parse");
    }
    return *report;
}

QString modelText(const ChainDifferenceModel &model, int row, int role)
{
    return model.data(model.index(row), role).toString();
}

}

void FirewallBackupTest::readsTheDaemonReport()
{
    const FirewallReport report = parsedReport();
    QVERIFY(report.hasBackup);
    QCOMPARE(report.backupSavedAt, QDateTime(QDate(2026, 12, 1), QTime(9, 30), Qt::UTC));
    QCOMPARE(report.backupOsVersion, QStringLiteral("5.2.0.22"));
    QCOMPARE(report.differences.size(), 4);
    QCOMPARE(report.differences.at(2).family, QStringLiteral("ipv6"));
    QVERIFY(report.differences.at(2).saved.has_value());
    QVERIFY(!report.differences.at(2).live.has_value());
}

void FirewallBackupTest::readsAReportWithoutBackup()
{
    const FirewallReport report =
        parsedReport(R"({"backup": null, "intercepting": true, "sailSnitchEntries": 2, "families": []})");
    QVERIFY(!report.hasBackup);
    QVERIFY(report.intercepting);
    QCOMPARE(report.sailSnitchEntries, 2);
}

void FirewallBackupTest::refusesReportsWithoutInterceptionState_data()
{
    QTest::addColumn<QByteArray>("json");
    QTest::newRow("not json") << QByteArray("refused");
    QTest::newRow("array") << QByteArray("[]");
    QTest::newRow("no interception state") << QByteArray(R"({"backup": null})");
    QTest::newRow("interception as text") << QByteArray(R"({"intercepting": "false"})");
}

void FirewallBackupTest::refusesReportsWithoutInterceptionState()
{
    QFETCH(QByteArray, json);
    QVERIFY(!FirewallReportJson::parse(json).has_value());
}

void FirewallBackupTest::describesEachKindOfDifference()
{
    ChainDifferenceModel model;
    model.setDifferences(parsedReport().differences);

    QCOMPARE(model.rowCount(), 4);
    QCOMPARE(modelText(model, 0, ChainDifferenceModel::LocationRole), QStringLiteral("IPv4 filter connman-INPUT"));
    QCOMPARE(modelText(model, 0, ChainDifferenceModel::DescriptionRole),
             QStringLiteral("14 rules in the backup, 16 now"));
    QCOMPARE(modelText(model, 1, ChainDifferenceModel::DescriptionRole),
             QStringLiteral("policy DROP in the backup, ACCEPT now"));
    QCOMPARE(modelText(model, 2, ChainDifferenceModel::DescriptionRole),
             QStringLiteral("missing now, 1 rules in the backup"));
    QCOMPARE(modelText(model, 3, ChainDifferenceModel::DescriptionRole), QStringLiteral("not in the backup, 2 rules now"));
}

void FirewallBackupTest::hidesChainNamesTheDaemonHid()
{
    ChainDifference hidden;
    hidden.family = QStringLiteral("ipv6");
    hidden.table = QStringLiteral("filter");
    hidden.chain = QStringLiteral("leaked-name");
    hidden.nameHidden = true;
    hidden.live = ChainCount{QString(), 1};
    ChainDifferenceModel model;
    model.setDifferences({hidden});

    const QString location = modelText(model, 0, ChainDifferenceModel::LocationRole);
    QVERIFY(!location.contains(QStringLiteral("leaked-name")));
    QCOMPARE(location, QStringLiteral("IPv6 filter (name hidden)"));
}

void FirewallBackupTest::restoreNeedsABackupAndSailSnitchRemoved()
{
    FirewallBackupStatus status;
    QVERIFY(!status.canRestore());

    status.applyReport(parsedReport());
    QVERIFY(status.canRestore());
    QVERIFY(!status.matchesBackup());

    status.applyReport(
        parsedReport(R"({"backup": {"savedUtc": "2026-12-01T09:30:00Z", "osVersion": "5.2"}, "intercepting": true,
                         "sailSnitchEntries": 0, "families": []})"));
    QVERIFY(!status.canRestore());
    QVERIFY(status.matchesBackup());

    status.applyReport(parsedReport(R"({"backup": null, "intercepting": false, "sailSnitchEntries": 0, "families": []})"));
    QVERIFY(!status.canRestore());

    status.applyReport(
        parsedReport(R"({"backup": {"savedUtc": "2026-12-01T09:30:00Z", "osVersion": "5.2"}, "intercepting": false,
                         "sailSnitchEntries": 1, "families": []})"));
    QVERIFY(!status.canRestore());

    QSignalSpy restores(&status, &FirewallBackupStatus::restoreRequested);
    status.restoreBackup();
    QCOMPARE(restores.count(), 0);
}

void FirewallBackupTest::requestsWaitForTheRunningOne()
{
    FirewallBackupStatus status;
    status.applyReport(parsedReport());
    QSignalSpy restores(&status, &FirewallBackupStatus::restoreRequested);
    QSignalSpy removals(&status, &FirewallBackupStatus::removeRequested);

    status.restoreBackup();
    status.restoreBackup();
    status.removeSailSnitch();
    QCOMPARE(restores.count(), 1);
    QCOMPARE(removals.count(), 0);
    QVERIFY(status.busy());

    status.applyReport(parsedReport());
    QVERIFY(!status.busy());
    status.removeSailSnitch();
    QCOMPARE(removals.count(), 1);
}

void FirewallBackupTest::missingAgentAsksForARestart()
{
    FirewallBackupStatus status;
    QSignalSpy refreshes(&status, &FirewallBackupStatus::refreshRequested);
    QSignalSpy removals(&status, &FirewallBackupStatus::removeRequested);

    status.refresh();
    status.showAgentMissing();
    status.removeSailSnitch();

    QCOMPARE(refreshes.count(), 1);
    QCOMPARE(status.state(), FirewallBackupStatus::RestartNeeded);
    QVERIFY(!status.busy());
    QCOMPARE(removals.count(), 0);
}

void FirewallBackupTest::problemsKeepTheLastReport()
{
    FirewallBackupStatus status;
    status.showProblem(QStringLiteral("not reachable"));
    QCOMPARE(status.state(), FirewallBackupStatus::Unavailable);

    status.applyReport(parsedReport());
    status.restoreBackup();
    status.showProblem(QStringLiteral("refused"));
    QCOMPARE(status.state(), FirewallBackupStatus::Ready);
    QCOMPARE(status.problem(), QStringLiteral("refused"));
    QVERIFY(status.hasBackup());
    QVERIFY(!status.busy());
}

void FirewallBackupTest::setupProgressPersists()
{
    QTemporaryDir directory;
    QVERIFY(directory.isValid());
    const QString filePath = directory.path() + QStringLiteral("/App/setup.ini");

    SetupProgress first(filePath);
    QVERIFY(!first.completed());
    QSignalSpy completions(&first, &SetupProgress::completedChanged);
    first.markCompleted();
    first.markCompleted();
    QCOMPARE(completions.count(), 1);

    SetupProgress afterRestart(filePath);
    QVERIFY(afterRestart.completed());
}

QTEST_MAIN(FirewallBackupTest)

#include "tst_firewallbackup.moc"
