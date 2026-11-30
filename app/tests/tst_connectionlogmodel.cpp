#include "apps/appnames.h"
#include "connections/connectionlogmodel.h"

#include <QTemporaryDir>
#include <QtTest>

class ConnectionLogModelTest : public QObject
{
    Q_OBJECT

private slots:
    void exposesEventByRoleName();
    void showsIpWhenHostIsUnknown();
    void keepsAgentOrderNewestFirst();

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

QTEST_GUILESS_MAIN(ConnectionLogModelTest)
#include "tst_connectionlogmodel.moc"
