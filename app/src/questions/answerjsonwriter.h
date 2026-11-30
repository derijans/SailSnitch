#pragma once

#include <QByteArray>
#include <QString>
#include <QStringList>

struct PromptAnswer {
    QString action;
    QString duration;
    QString target;
    QString domain;
    QStringList alsoMatch;
};

namespace AnswerJsonWriter {

QByteArray write(const PromptAnswer &answer);

}
