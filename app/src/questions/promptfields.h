#pragma once

#include "connections/connection.h"

#include <QString>
#include <QVector>

struct FieldChoice {
    QString field;
    QString text;
};

namespace PromptFields {

QVector<FieldChoice> forConnection(const Connection &connection);

}
