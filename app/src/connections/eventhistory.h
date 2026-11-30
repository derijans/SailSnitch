#pragma once

#include "connection.h"

#include <QVector>

#include <optional>

namespace EventHistory {

std::optional<int> newEventCount(const QVector<ConnectionEvent> &shownNewestFirst,
                                 const QVector<ConnectionEvent> &latestNewestFirst);

}
