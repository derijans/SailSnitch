#include "appservice.h"

#include <QDBusError>

namespace {

const QString serviceName = QStringLiteral("org.sailsnitch.App");
const QString objectPath = QStringLiteral("/org/sailsnitch/App");

}

AppService::AppService(QObject *parent)
    : QObject(parent)
{
}

bool AppService::publish(QDBusConnection bus)
{
    if (!bus.registerObject(objectPath, this, QDBusConnection::ExportScriptableInvokables)) {
        qWarning("Cannot export %s", qUtf8Printable(objectPath));
        return false;
    }
    if (!bus.registerService(serviceName)) {
        qWarning("Cannot own bus name %s: %s", qUtf8Printable(serviceName),
                 qUtf8Printable(bus.lastError().message()));
        return false;
    }
    return true;
}

void AppService::ShowQuestion(const QString &token)
{
    emit questionRequested(token);
}
