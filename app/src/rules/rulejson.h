#pragma once

#include "rule.h"

#include <QVector>

#include <optional>

class QByteArray;

namespace RuleJson {

std::optional<QVector<Rule>> parseList(const QByteArray &json);

}
