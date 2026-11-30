#include "promptfields.h"

#include <QCoreApplication>

namespace {

FieldChoice fieldChoice(const char *field, const char *text, const QString &value)
{
    return {QLatin1String(field), QCoreApplication::translate("PromptFields", text).arg(value)};
}

}

QVector<FieldChoice> PromptFields::forConnection(const Connection &connection)
{
    QVector<FieldChoice> choices;
    if (!connection.destinationHost.isEmpty()) {
        choices.append(fieldChoice("dest.host", QT_TRANSLATE_NOOP("PromptFields", "Host %1"),
                                   connection.destinationHost));
    }
    if (!connection.destinationIp.isEmpty()) {
        choices.append(
            fieldChoice("dest.ip", QT_TRANSLATE_NOOP("PromptFields", "Destination IP %1"), connection.destinationIp));
    }
    if (connection.destinationPort != 0) {
        choices.append(fieldChoice("dest.port", QT_TRANSLATE_NOOP("PromptFields", "Destination port %1"),
                                   QString::number(connection.destinationPort)));
    }
    choices.append(
        fieldChoice("user.id", QT_TRANSLATE_NOOP("PromptFields", "User id %1"), QString::number(connection.userId)));
    if (connection.processId != 0) {
        choices.append(fieldChoice("process.id", QT_TRANSLATE_NOOP("PromptFields", "Process id %1"),
                                   QString::number(connection.processId)));
    }
    if (connection.hasChecksum) {
        choices.append({QStringLiteral("process.hash.md5"),
                        QCoreApplication::translate("PromptFields", QT_TRANSLATE_NOOP("PromptFields", "Program checksum"))});
    }
    return choices;
}
