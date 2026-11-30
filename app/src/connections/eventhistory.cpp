#include "eventhistory.h"

#include <algorithm>

namespace {

bool continuesFrom(const QVector<ConnectionEvent> &shown, const QVector<ConnectionEvent> &latest, int newCount)
{
    const int overlap = std::min(shown.size(), latest.size() - newCount);
    return std::equal(shown.cbegin(), shown.cbegin() + overlap, latest.cbegin() + newCount);
}

}

std::optional<int> EventHistory::newEventCount(const QVector<ConnectionEvent> &shownNewestFirst,
                                               const QVector<ConnectionEvent> &latestNewestFirst)
{
    if (shownNewestFirst.isEmpty()) {
        return latestNewestFirst.size();
    }
    const int newCount = latestNewestFirst.indexOf(shownNewestFirst.first());
    if (newCount < 0 || !continuesFrom(shownNewestFirst, latestNewestFirst, newCount)) {
        return std::nullopt;
    }
    return newCount;
}
