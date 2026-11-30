#include "answerjsonwriter.h"

#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

QByteArray AnswerJsonWriter::write(const PromptAnswer &answer)
{
    QJsonObject object{
        {QStringLiteral("action"), answer.action},
        {QStringLiteral("duration"), answer.duration},
        {QStringLiteral("target"), answer.target},
    };
    if (!answer.domain.isEmpty()) {
        object.insert(QStringLiteral("domain"), answer.domain);
    }
    if (!answer.alsoMatch.isEmpty()) {
        object.insert(QStringLiteral("alsoMatch"), QJsonArray::fromStringList(answer.alsoMatch));
    }
    return QJsonDocument(object).toJson(QJsonDocument::Compact);
}
