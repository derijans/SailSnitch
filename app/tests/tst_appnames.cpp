#include "apps/appnames.h"

#include <QDir>
#include <QFile>
#include <QTemporaryDir>
#include <QtTest>

class AppNamesTest : public QObject
{
    Q_OBJECT

private slots:
    void init();
    void namesSandboxedAppFromDesktopEntry();
    void ignoresNameOutsideDesktopEntryGroup();
    void fallsBackToDesktopIdWithoutDesktopFile();
    void neverReadsOutsideApplicationsDir();
    void namesSystemServiceByUnit();
    void namesBinaryByFileName();
    void keepsUnknownIdentity();

private:
    void writeFile(const QString &path, const QByteArray &content);

    QTemporaryDir m_root;
    QString m_applicationsDir;
};

void AppNamesTest::init()
{
    QVERIFY(m_root.isValid());
    m_applicationsDir = m_root.path() + QStringLiteral("/applications");
    QVERIFY(QDir().mkpath(m_applicationsDir));
}

void AppNamesTest::writeFile(const QString &path, const QByteArray &content)
{
    QFile file(path);
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), qint64(content.size()));
}

void AppNamesTest::namesSandboxedAppFromDesktopEntry()
{
    writeFile(m_applicationsDir + QStringLiteral("/sailfish-browser.desktop"),
              "[Desktop Entry]\nType=Application\nName[de]=Browser DE\nName=Browser\nExec=/usr/bin/sailfish-browser\n");
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("app:sailfish-browser")), QStringLiteral("Browser"));
}

void AppNamesTest::ignoresNameOutsideDesktopEntryGroup()
{
    writeFile(m_applicationsDir + QStringLiteral("/jolla-camera.desktop"),
              "[Desktop Action Selfie]\nName=Selfie\n\n[Desktop Entry]\nName=Camera\n");
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("app:jolla-camera")), QStringLiteral("Camera"));
}

void AppNamesTest::fallsBackToDesktopIdWithoutDesktopFile()
{
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("app:not-installed")), QStringLiteral("not-installed"));
}

void AppNamesTest::neverReadsOutsideApplicationsDir()
{
    writeFile(m_root.path() + QStringLiteral("/outside.desktop"), "[Desktop Entry]\nName=Outside\n");
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("app:../outside")), QStringLiteral("../outside"));
}

void AppNamesTest::namesSystemServiceByUnit()
{
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("unit:connman.service")), QStringLiteral("connman.service"));
}

void AppNamesTest::namesBinaryByFileName()
{
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("exe:/usr/bin/curl")), QStringLiteral("curl"));
}

void AppNamesTest::keepsUnknownIdentity()
{
    AppNames names(m_applicationsDir);

    QCOMPARE(names.displayName(QStringLiteral("unknown:pid-17")), QStringLiteral("unknown:pid-17"));
}

QTEST_GUILESS_MAIN(AppNamesTest)
#include "tst_appnames.moc"
