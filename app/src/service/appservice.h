#pragma once

#include <QDBusConnection>
#include <QObject>

class AppService : public QObject
{
    Q_OBJECT
    Q_CLASSINFO("D-Bus Interface", "org.sailsnitch.App")

public:
    explicit AppService(QObject *parent = nullptr);

    bool publish(QDBusConnection bus);

    Q_SCRIPTABLE Q_INVOKABLE void ShowQuestion(const QString &token);

signals:
    void questionRequested(const QString &token);
};
