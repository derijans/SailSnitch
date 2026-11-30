#include "prompttargets.h"

#include <QCoreApplication>
#include <QStringList>

namespace {

constexpr int minDomainLabels = 2;

QString translated(const char *text)
{
    return QCoreApplication::translate("PromptTargets", text);
}

TargetChoice allAppsChoice(const QString &target, const char *text, const QString &value)
{
    return {target, QString(), translated(text).arg(value), true};
}

QVector<TargetChoice> domainChoices(const QString &host)
{
    QVector<TargetChoice> choices;
    const QStringList labels = host.toLower().split(QLatin1Char('.'));
    for (int first = 0; labels.size() - first >= minDomainLabels; ++first) {
        const QString domain = labels.mid(first).join(QLatin1Char('.'));
        choices.append({QStringLiteral("domain"), domain,
                        translated(QT_TRANSLATE_NOOP("PromptTargets", "Every app to *.%1")).arg(domain), true});
    }
    return choices;
}

QVector<TargetChoice> commandChoices(const Connection &connection)
{
    const QString commandLine = connection.processArgs.join(QLatin1Char(' '));
    if (commandLine.isEmpty()) {
        return {};
    }
    if (connection.appVerified) {
        return {{QStringLiteral("command"), QString(),
                 translated(QT_TRANSLATE_NOOP("PromptTargets", "This app with command line %1 (unverified)"))
                     .arg(commandLine),
                 false}};
    }
    return {allAppsChoice(QStringLiteral("command"),
                          QT_TRANSLATE_NOOP("PromptTargets", "Every process with command line %1 (unverified)"),
                          commandLine)};
}

QVector<TargetChoice> destinationChoices(const Connection &connection)
{
    QVector<TargetChoice> choices;
    if (!connection.destinationHost.isEmpty()) {
        choices.append(allAppsChoice(QStringLiteral("dest.host"),
                                     QT_TRANSLATE_NOOP("PromptTargets", "Every app to host %1"),
                                     connection.destinationHost));
        choices += domainChoices(connection.destinationHost);
    }
    if (!connection.destinationIp.isEmpty()) {
        choices.append(allAppsChoice(QStringLiteral("dest.ip"),
                                     QT_TRANSLATE_NOOP("PromptTargets", "Every app to IP %1"),
                                     connection.destinationIp));
    }
    if (connection.destinationPort != 0) {
        choices.append(allAppsChoice(QStringLiteral("dest.port"),
                                     QT_TRANSLATE_NOOP("PromptTargets", "Every app to port %1"),
                                     QString::number(connection.destinationPort)));
    }
    return choices;
}

QVector<TargetChoice> processOwnerChoices(const Connection &connection)
{
    QVector<TargetChoice> choices{allAppsChoice(QStringLiteral("user.id"),
                                                QT_TRANSLATE_NOOP("PromptTargets", "Every app of user id %1"),
                                                QString::number(connection.userId))};
    if (connection.processId != 0) {
        choices.append({PromptTargets::processTarget, QString(),
                        translated(QT_TRANSLATE_NOOP("PromptTargets", "Process id %1 only")).arg(connection.processId),
                        false});
    }
    return choices;
}

}

QVector<TargetChoice> PromptTargets::forQuestion(const OpenQuestion &question)
{
    const Connection &connection = question.details.connection;
    QVector<TargetChoice> choices{
        {appTarget, QString(), translated(QT_TRANSLATE_NOOP("PromptTargets", "This app: %1")).arg(question.appName),
         false},
    };
    choices += commandChoices(connection);
    choices += destinationChoices(connection);
    choices += processOwnerChoices(connection);
    return choices;
}
