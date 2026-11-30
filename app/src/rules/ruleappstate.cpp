#include "ruleappstate.h"

#include "apps/appidentity.h"

#include <QCoreApplication>

namespace {

QString translated(const char *text)
{
    return QCoreApplication::translate("RuleAppState", text);
}

}

QString RuleAppState::describe(const QJsonObject &appOperator)
{
    if (appOperator.isEmpty()) {
        return translated(QT_TRANSLATE_NOOP("RuleAppState", "Applies to every app"));
    }
    const QString identity = appOperator.value(QLatin1String("data")).toString();
    if (appOperator.value(QLatin1String("type")).toString() != QLatin1String("simple")) {
        return translated(QT_TRANSLATE_NOOP("RuleAppState", "Pattern that can match several apps"));
    }
    if (identity.startsWith(AppIdentity::appPrefix)) {
        return translated(QT_TRANSLATE_NOOP("RuleAppState", "Verified sandboxed app"));
    }
    if (identity.startsWith(AppIdentity::unitPrefix)) {
        return translated(QT_TRANSLATE_NOOP("RuleAppState", "Verified system service"));
    }
    return translated(QT_TRANSLATE_NOOP("RuleAppState", "Program, identity not verified"));
}
