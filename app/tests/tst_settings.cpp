#include "settings/daemonsettingsmodel.h"
#include "settings/promptsettings.h"
#include "settings/settingsjson.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QSignalSpy>
#include <QtTest>

class SettingsTest : public QObject
{
    Q_OBJECT

private slots:
    void readsTheAgentSettings();
    void refusesIncompleteSettings_data();
    void refusesIncompleteSettings();
    void writesPromptDefaultsForTheAgent();
    void requestsNothingBeforeTheSettingsLoad();
    void choosingTheTargetUnchecksItsField();
    void ignoresTheTargetAsAlsoMatchField();
    void requestsOnlyRealChanges();
    void daemonSettingsNeedTheConnectedDaemon();
    void daemonSettingsAnnounceOnlyChanges();
};

namespace {

const QByteArray agentSettingsJson = R"({
    "prompt": {"action": "allow", "duration": "15m", "target": "dest.host", "alsoMatch": ["dest.port"]},
    "promptTimeoutSeconds": 45,
    "quietPeriodSeconds": 0,
    "limits": {"promptTimeoutMinSeconds": 10, "promptTimeoutMaxSeconds": 110, "quietPeriodMaxSeconds": 300},
    "daemon": {"connected": true, "known": true, "defaultAction": "deny", "logLevel": "info", "intercepting": true}
})";

AgentSettings loadedSettings()
{
    const auto settings = SettingsJson::parse(agentSettingsJson);
    if (!settings) {
        qFatal("The test settings JSON does not parse");
    }
    return *settings;
}

QJsonObject requestedDefaults(const QSignalSpy &spy)
{
    return QJsonDocument::fromJson(spy.last().at(0).toString().toUtf8()).object();
}

}

void SettingsTest::readsTheAgentSettings()
{
    QVERIFY(SettingsJson::parse(agentSettingsJson).has_value());

    const AgentSettings settings = loadedSettings();
    QCOMPARE(settings.prompt.action, QStringLiteral("allow"));
    QCOMPARE(settings.prompt.duration, QStringLiteral("15m"));
    QCOMPARE(settings.prompt.target, QStringLiteral("dest.host"));
    QCOMPARE(settings.prompt.alsoMatch, QStringList{QStringLiteral("dest.port")});
    QCOMPARE(settings.promptTimeoutSeconds, 45);
    QCOMPARE(settings.quietPeriodSeconds, 0);
    QCOMPARE(settings.limits.promptTimeoutMaxSeconds, 110);
    QCOMPARE(settings.limits.quietPeriodMaxSeconds, 300);
    QVERIFY(settings.daemon.connected && settings.daemon.known && settings.daemon.intercepting);
    QCOMPARE(settings.daemon.defaultAction, QStringLiteral("deny"));
    QCOMPARE(settings.daemon.logLevel, QStringLiteral("info"));
}

void SettingsTest::refusesIncompleteSettings_data()
{
    QTest::addColumn<QByteArray>("json");
    QTest::newRow("not json") << QByteArray("settings");
    QTest::newRow("array") << QByteArray("[]");
    QTest::newRow("no prompt") << QByteArray(R"({"promptTimeoutSeconds": 30, "quietPeriodSeconds": 30})");
    QTest::newRow("prompt without fields")
        << QByteArray(R"({"prompt": {"action": "deny", "duration": "once", "target": "app"},
                          "promptTimeoutSeconds": 30, "quietPeriodSeconds": 30})");
    QTest::newRow("timeout as text")
        << QByteArray(R"({"prompt": {"action": "deny", "duration": "once", "target": "app", "alsoMatch": []},
                          "promptTimeoutSeconds": "30", "quietPeriodSeconds": 30})");
}

void SettingsTest::refusesIncompleteSettings()
{
    QFETCH(QByteArray, json);

    QVERIFY(!SettingsJson::parse(json).has_value());
}

void SettingsTest::writesPromptDefaultsForTheAgent()
{
    const PromptDefaults defaults{QStringLiteral("reject"), QStringLiteral("always"), QStringLiteral("dest.ip"), {}};

    const QJsonObject written = QJsonDocument::fromJson(SettingsJson::writePromptDefaults(defaults)).object();

    QCOMPARE(written.value(QLatin1String("action")).toString(), QStringLiteral("reject"));
    QCOMPARE(written.value(QLatin1String("duration")).toString(), QStringLiteral("always"));
    QCOMPARE(written.value(QLatin1String("target")).toString(), QStringLiteral("dest.ip"));
    QVERIFY(written.value(QLatin1String("alsoMatch")).isArray());
}

void SettingsTest::requestsNothingBeforeTheSettingsLoad()
{
    PromptSettings settings;
    const QSignalSpy requested(&settings, &PromptSettings::defaultsChangeRequested);

    settings.setAction(QStringLiteral("allow"));

    QCOMPARE(requested.count(), 0);
}

void SettingsTest::choosingTheTargetUnchecksItsField()
{
    PromptSettings settings;
    settings.apply(loadedSettings());
    const QSignalSpy requested(&settings, &PromptSettings::defaultsChangeRequested);

    settings.setTarget(QStringLiteral("dest.port"));

    QCOMPARE(requested.count(), 1);
    const QJsonObject defaults = requestedDefaults(requested);
    QCOMPARE(defaults.value(QLatin1String("target")).toString(), QStringLiteral("dest.port"));
    QCOMPARE(defaults.value(QLatin1String("alsoMatch")).toArray(), QJsonArray());
    QCOMPARE(defaults.value(QLatin1String("action")).toString(), QStringLiteral("allow"));
}

void SettingsTest::ignoresTheTargetAsAlsoMatchField()
{
    PromptSettings settings;
    settings.apply(loadedSettings());
    const QSignalSpy requested(&settings, &PromptSettings::defaultsChangeRequested);

    settings.setFieldChecked(QStringLiteral("dest.host"), true);
    settings.setFieldChecked(QStringLiteral("user.id"), true);

    QCOMPARE(requested.count(), 1);
    QCOMPARE(requestedDefaults(requested).value(QLatin1String("alsoMatch")).toArray(),
             (QJsonArray{QStringLiteral("dest.port"), QStringLiteral("user.id")}));
}

void SettingsTest::requestsOnlyRealChanges()
{
    PromptSettings settings;
    settings.apply(loadedSettings());
    const QSignalSpy defaultsRequested(&settings, &PromptSettings::defaultsChangeRequested);
    const QSignalSpy timeoutRequested(&settings, &PromptSettings::timeoutChangeRequested);
    const QSignalSpy quietRequested(&settings, &PromptSettings::quietPeriodChangeRequested);

    settings.setAction(QStringLiteral("allow"));
    settings.setFieldChecked(QStringLiteral("dest.port"), true);
    settings.setTimeoutSeconds(45);
    settings.setTimeoutSeconds(60);
    settings.setQuietPeriodSeconds(0);
    settings.setQuietPeriodSeconds(30);

    QCOMPARE(defaultsRequested.count(), 0);
    QCOMPARE(timeoutRequested.count(), 1);
    QCOMPARE(timeoutRequested.first().at(0).toUInt(), 60U);
    QCOMPARE(quietRequested.count(), 1);
    QCOMPARE(quietRequested.first().at(0).toUInt(), 30U);
}

void SettingsTest::daemonSettingsNeedTheConnectedDaemon()
{
    DaemonSettingsModel daemon;
    AgentSettings settings = loadedSettings();
    settings.daemon.connected = false;
    daemon.apply(settings);
    const QSignalSpy interceptionRequested(&daemon, &DaemonSettingsModel::interceptionChangeRequested);
    const QSignalSpy levelRequested(&daemon, &DaemonSettingsModel::logLevelChangeRequested);

    daemon.setIntercepting(false);
    daemon.setLogLevel(QStringLiteral("debug"));
    QCOMPARE(interceptionRequested.count() + levelRequested.count(), 0);

    settings.daemon.connected = true;
    daemon.apply(settings);
    daemon.setIntercepting(false);
    daemon.setLogLevel(QStringLiteral("debug"));
    daemon.setLogLevel(QStringLiteral("info"));

    QCOMPARE(interceptionRequested.count(), 1);
    QCOMPARE(interceptionRequested.first().at(0).toBool(), false);
    QCOMPARE(levelRequested.count(), 1);
}

void SettingsTest::daemonSettingsAnnounceOnlyChanges()
{
    DaemonSettingsModel daemon;
    const QSignalSpy changed(&daemon, &DaemonSettingsModel::changed);
    AgentSettings settings = loadedSettings();

    daemon.apply(settings);
    daemon.apply(settings);
    settings.daemon.intercepting = false;
    daemon.apply(settings);

    QCOMPARE(changed.count(), 2);
    QCOMPARE(daemon.intercepting(), false);
}

QTEST_GUILESS_MAIN(SettingsTest)
#include "tst_settings.moc"
