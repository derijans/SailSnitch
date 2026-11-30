#include "apps/appnames.h"
#include "connections/connectionlogmodel.h"

#include <QSignalSpy>
#include <QTemporaryDir>
#include <QtTest>

class ConnectionLogModelTest : public QObject
{
    Q_OBJECT

private slots:
    void exposesEventByRoleName();
    void showsIpWhenHostIsUnknown();
    void keepsAgentOrderNewestFirst();
    void addsNewEventsAtTopWithoutReset();
    void dropsEventsTheAgentNoLongerKeeps();
    void changesNothingWhenNoEventIsNew();
    void resetsWhenHistoryDoesNotContinue();
    void resetsWhenOlderEventsDiffer();

private:
    QTemporaryDir m_emptyApplicationsDir;
};

namespace {

ConnectionEvent makeEvent(const QString &host, const QString &ipAddress, qint64 msecsSinceEpoch)
{
    ConnectionEvent event;
    event.time = QDateTime::fromMSecsSinceEpoch(msecsSinceEpoch);
    event.connection.protocol = QStringLiteral("tcp");
    event.connection.destinationHost = host;
    event.connection.destinationIp = ipAddress;
    event.connection.destinationPort = 443;
    event.connection.appIdentity = QStringLiteral("unit:connman.service");
    event.connection.appVerified = true;
    event.ruleName = QStringLiteral("000-allow-system-services");
    event.ruleAction = QStringLiteral("allow");
    return event;
}

QVariant roleValue(const QAbstractItemModel &model, int row, const QByteArray &roleName)
{
    return model.index(row, 0).data(model.roleNames().key(roleName));
}

}

void ConnectionLogModelTest::exposesEventByRoleName()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    model.setEvents({makeEvent(QStringLiteral("ipv4.connman.net"), QStringLiteral("82.165.8.211"), 1000)});

    QCOMPARE(roleValue(model, 0, "time").toDateTime().toMSecsSinceEpoch(), Q_INT64_C(1000));
    QCOMPARE(roleValue(model, 0, "protocol").toString(), QStringLiteral("tcp"));
    QCOMPARE(roleValue(model, 0, "destination").toString(), QStringLiteral("ipv4.connman.net"));
    QCOMPARE(roleValue(model, 0, "destinationIp").toString(), QStringLiteral("82.165.8.211"));
    QCOMPARE(roleValue(model, 0, "destinationPort").toUInt(), 443U);
    QCOMPARE(roleValue(model, 0, "appIdentity").toString(), QStringLiteral("unit:connman.service"));
    QCOMPARE(roleValue(model, 0, "appName").toString(), QStringLiteral("connman.service"));
    QCOMPARE(roleValue(model, 0, "appVerified").toBool(), true);
    QCOMPARE(roleValue(model, 0, "ruleName").toString(), QStringLiteral("000-allow-system-services"));
    QCOMPARE(roleValue(model, 0, "ruleAction").toString(), QStringLiteral("allow"));
}

void ConnectionLogModelTest::showsIpWhenHostIsUnknown()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    model.setEvents({makeEvent(QString(), QStringLiteral("9.9.9.9"), 1000)});

    QCOMPARE(roleValue(model, 0, "destination").toString(), QStringLiteral("9.9.9.9"));
}

void ConnectionLogModelTest::keepsAgentOrderNewestFirst()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    model.setEvents({makeEvent(QStringLiteral("newer.example"), QString(), 2000),
                     makeEvent(QStringLiteral("older.example"), QString(), 1000)});

    QCOMPARE(model.count(), 2);
    QCOMPARE(roleValue(model, 0, "destination").toString(), QStringLiteral("newer.example"));
    QCOMPARE(roleValue(model, 1, "destination").toString(), QStringLiteral("older.example"));
}

void ConnectionLogModelTest::addsNewEventsAtTopWithoutReset()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    const ConnectionEvent older = makeEvent(QStringLiteral("older.example"), QString(), 1000);
    const ConnectionEvent old = makeEvent(QStringLiteral("old.example"), QString(), 2000);
    model.setEvents({old, older});
    const QSignalSpy reset(&model, &QAbstractItemModel::modelReset);
    const QSignalSpy inserted(&model, &QAbstractItemModel::rowsInserted);

    model.setEvents({makeEvent(QStringLiteral("new.example"), QString(), 3000), old, older});

    QCOMPARE(reset.count(), 0);
    QCOMPARE(inserted.count(), 1);
    QCOMPARE(inserted.first().at(1).toInt(), 0);
    QCOMPARE(inserted.first().at(2).toInt(), 0);
    QCOMPARE(model.count(), 3);
    QCOMPARE(roleValue(model, 0, "destination").toString(), QStringLiteral("new.example"));
    QCOMPARE(roleValue(model, 2, "destination").toString(), QStringLiteral("older.example"));
}

void ConnectionLogModelTest::dropsEventsTheAgentNoLongerKeeps()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    const ConnectionEvent old = makeEvent(QStringLiteral("old.example"), QString(), 2000);
    model.setEvents({old, makeEvent(QStringLiteral("dropped.example"), QString(), 1000)});
    const QSignalSpy removed(&model, &QAbstractItemModel::rowsRemoved);

    model.setEvents({makeEvent(QStringLiteral("new.example"), QString(), 3000), old});

    QCOMPARE(removed.count(), 1);
    QCOMPARE(removed.first().at(1).toInt(), 2);
    QCOMPARE(model.count(), 2);
    QCOMPARE(roleValue(model, 1, "destination").toString(), QStringLiteral("old.example"));
}

void ConnectionLogModelTest::changesNothingWhenNoEventIsNew()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    const QVector<ConnectionEvent> events{makeEvent(QStringLiteral("b.example"), QString(), 2000),
                                          makeEvent(QStringLiteral("a.example"), QString(), 1000)};
    model.setEvents(events);
    const QSignalSpy reset(&model, &QAbstractItemModel::modelReset);
    const QSignalSpy inserted(&model, &QAbstractItemModel::rowsInserted);
    const QSignalSpy removed(&model, &QAbstractItemModel::rowsRemoved);

    model.setEvents(events);

    QCOMPARE(reset.count() + inserted.count() + removed.count(), 0);
}

void ConnectionLogModelTest::resetsWhenHistoryDoesNotContinue()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    model.setEvents({makeEvent(QStringLiteral("before-restart.example"), QString(), 1000)});
    const QSignalSpy reset(&model, &QAbstractItemModel::modelReset);

    model.setEvents({makeEvent(QStringLiteral("after-restart.example"), QString(), 5000)});

    QCOMPARE(reset.count(), 1);
    QCOMPARE(model.count(), 1);
    QCOMPARE(roleValue(model, 0, "destination").toString(), QStringLiteral("after-restart.example"));
}

void ConnectionLogModelTest::resetsWhenOlderEventsDiffer()
{
    AppNames names(m_emptyApplicationsDir.path());
    ConnectionLogModel model(names);
    const ConnectionEvent newestShown = makeEvent(QStringLiteral("b.example"), QString(), 2000);
    model.setEvents({newestShown, makeEvent(QStringLiteral("a.example"), QString(), 1000)});
    const QSignalSpy reset(&model, &QAbstractItemModel::modelReset);

    model.setEvents({makeEvent(QStringLiteral("c.example"), QString(), 3000), newestShown,
                     makeEvent(QStringLiteral("x.example"), QString(), 1500)});

    QCOMPARE(reset.count(), 1);
    QCOMPARE(roleValue(model, 2, "destination").toString(), QStringLiteral("x.example"));
}

QTEST_GUILESS_MAIN(ConnectionLogModelTest)
#include "tst_connectionlogmodel.moc"
