#pragma once

#include "questionqueue.h"

#include <QString>
#include <QVector>

struct TargetChoice {
    QString target;
    QString domain;
    QString text;
    bool coversAllApps = false;
};

namespace PromptTargets {

inline const QString appTarget = QStringLiteral("app");
inline const QString processTarget = QStringLiteral("process.id");

QVector<TargetChoice> forQuestion(const OpenQuestion &question);

}
