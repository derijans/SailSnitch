#pragma once

#include "rule.h"

#include <QByteArray>
#include <QVector>

#include <optional>

namespace RuleJson {

std::optional<QVector<Rule>> parseList(const QByteArray &json);
QByteArray toJson(const Rule &rule);

}
