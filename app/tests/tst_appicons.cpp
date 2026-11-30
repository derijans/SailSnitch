#include "apps/appicons.h"

#include <QDir>
#include <QFile>
#include <QTemporaryDir>
#include <QUrl>
#include <QtTest>

class AppIconsTest : public QObject
{
    Q_OBJECT

private slots:
    void init();
    void usesThemeProviderForSailfishLauncherIcon();
    void prefersLargestInstalledLauncherIcon();
    void fallsBackToThemeProviderForUninstalledIcon();
    void usesAbsoluteIconPath();
    void hasNoIconWithoutDesktopIcon();
    void hasNoIconForServicesAndBinaries();
    void neverReadsOutsideApplicationsDir();
    void rejectsIconNameWithPath();

private:
    void writeDesktopFile(const QString &desktopId, const QByteArray &iconLine);
    void writeIconFile(const QString &size, const QString &iconName);
    [[nodiscard]] QString installedIconUrl(const QString &size, const QString &iconName) const;

    QTemporaryDir m_root;
    QString m_applicationsDir;
    QString m_iconThemeDir;
};

void AppIconsTest::init()
{
    QVERIFY(m_root.isValid());
    m_applicationsDir = m_root.path() + QStringLiteral("/applications");
    m_iconThemeDir = m_root.path() + QStringLiteral("/hicolor");
    QVERIFY(QDir().mkpath(m_applicationsDir));
}

void AppIconsTest::writeDesktopFile(const QString &desktopId, const QByteArray &iconLine)
{
    QFile file(m_applicationsDir + QLatin1Char('/') + desktopId + QStringLiteral(".desktop"));
    QVERIFY(file.open(QIODevice::WriteOnly));
    const QByteArray content = "[Desktop Entry]\nType=Application\nName=Some app\n" + iconLine + "\n";
    QCOMPARE(file.write(content), qint64(content.size()));
}

void AppIconsTest::writeIconFile(const QString &size, const QString &iconName)
{
    const QString appsDir = m_iconThemeDir + QLatin1Char('/') + size + QStringLiteral("/apps");
    QVERIFY(QDir().mkpath(appsDir));
    QFile file(appsDir + QLatin1Char('/') + iconName + QStringLiteral(".png"));
    QVERIFY(file.open(QIODevice::WriteOnly));
}

QString AppIconsTest::installedIconUrl(const QString &size, const QString &iconName) const
{
    return QUrl::fromLocalFile(m_iconThemeDir + QLatin1Char('/') + size + QStringLiteral("/apps/") + iconName +
                               QStringLiteral(".png"))
        .toString();
}

void AppIconsTest::usesThemeProviderForSailfishLauncherIcon()
{
    writeDesktopFile(QStringLiteral("sailfish-browser"), "Icon=icon-launcher-browser");
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QCOMPARE(icons.iconSource(QStringLiteral("app:sailfish-browser")),
             QStringLiteral("image://theme/icon-launcher-browser"));
}

void AppIconsTest::prefersLargestInstalledLauncherIcon()
{
    writeDesktopFile(QStringLiteral("harbour-weather"), "Icon=harbour-weather");
    writeIconFile(QStringLiteral("86x86"), QStringLiteral("harbour-weather"));
    writeIconFile(QStringLiteral("128x128"), QStringLiteral("harbour-weather"));
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QCOMPARE(icons.iconSource(QStringLiteral("app:harbour-weather")),
             installedIconUrl(QStringLiteral("128x128"), QStringLiteral("harbour-weather")));
}

void AppIconsTest::fallsBackToThemeProviderForUninstalledIcon()
{
    writeDesktopFile(QStringLiteral("jolla-clock"), "Icon=jolla-clock");
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QCOMPARE(icons.iconSource(QStringLiteral("app:jolla-clock")), QStringLiteral("image://theme/jolla-clock"));
}

void AppIconsTest::usesAbsoluteIconPath()
{
    writeDesktopFile(QStringLiteral("custom"), "Icon=/usr/share/custom/icon.png");
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QCOMPARE(icons.iconSource(QStringLiteral("app:custom")), QStringLiteral("file:///usr/share/custom/icon.png"));
}

void AppIconsTest::hasNoIconWithoutDesktopIcon()
{
    writeDesktopFile(QStringLiteral("no-icon"), "X-Comment=none");
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QVERIFY(icons.iconSource(QStringLiteral("app:no-icon")).isEmpty());
    QVERIFY(icons.iconSource(QStringLiteral("app:not-installed")).isEmpty());
}

void AppIconsTest::hasNoIconForServicesAndBinaries()
{
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QVERIFY(icons.iconSource(QStringLiteral("unit:connman.service")).isEmpty());
    QVERIFY(icons.iconSource(QStringLiteral("exe:/usr/bin/curl")).isEmpty());
}

void AppIconsTest::neverReadsOutsideApplicationsDir()
{
    QFile outside(m_root.path() + QStringLiteral("/secret.desktop"));
    QVERIFY(outside.open(QIODevice::WriteOnly));
    outside.write("[Desktop Entry]\nIcon=icon-launcher-secret\n");
    outside.close();
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QVERIFY(icons.iconSource(QStringLiteral("app:../secret")).isEmpty());
}

void AppIconsTest::rejectsIconNameWithPath()
{
    writeDesktopFile(QStringLiteral("sneaky"), "Icon=../../secret");
    AppIcons icons(m_applicationsDir, m_iconThemeDir);

    QVERIFY(icons.iconSource(QStringLiteral("app:sneaky")).isEmpty());
}

QTEST_GUILESS_MAIN(AppIconsTest)
#include "tst_appicons.moc"
