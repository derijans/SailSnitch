#include "backend.h"

#include <QDBusConnection>
#include <QGuiApplication>
#include <QQmlContext>
#include <QQuickView>
#include <QScopedPointer>

#include <sailfishapp.h>

int main(int argc, char *argv[])
{
    const QScopedPointer<QGuiApplication> application(SailfishApp::application(argc, argv));
    const QDBusConnection sessionBus = QDBusConnection::sessionBus();
    Backend backend(sessionBus);
    backend.publishAppService(sessionBus);

    const QScopedPointer<QQuickView> view(SailfishApp::createView());
    view->rootContext()->setContextProperty(QStringLiteral("backend"), &backend);
    view->setSource(SailfishApp::pathToMainQml());
    view->show();
    return QGuiApplication::exec();
}
