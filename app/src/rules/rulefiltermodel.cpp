#include "rulefiltermodel.h"

#include "rulelistmodel.h"

#include <algorithm>
#include <array>

namespace {

constexpr std::array searchedRoles{
    RuleListModel::NameRole,
    RuleListModel::AppNameRole,
    RuleListModel::AppIdentityRole,
    RuleListModel::DestinationRole,
};

QString textOf(const QModelIndex &index, RuleListModel::Role role)
{
    return index.data(role).toString();
}

int compareAppNamesWithAnyAppLast(const QString &left, const QString &right)
{
    if (left.isEmpty() != right.isEmpty()) {
        return left.isEmpty() ? 1 : -1;
    }
    return QString::localeAwareCompare(left.toCaseFolded(), right.toCaseFolded());
}

}

RuleFilterModel::RuleFilterModel(QObject *parent)
    : QSortFilterProxyModel(parent)
{
}

void RuleFilterModel::setSourceModel(QAbstractItemModel *sourceModel)
{
    QSortFilterProxyModel::setSourceModel(sourceModel);
    sort(0);
}

QString RuleFilterModel::searchText() const
{
    return m_searchText;
}

void RuleFilterModel::setSearchText(const QString &searchText)
{
    const QString trimmed = searchText.trimmed();
    if (trimmed == m_searchText) {
        return;
    }
    m_searchText = trimmed;
    invalidateFilter();
    emit searchTextChanged();
}

bool RuleFilterModel::filterAcceptsRow(int sourceRow, const QModelIndex &sourceParent) const
{
    if (m_searchText.isEmpty()) {
        return true;
    }
    const QModelIndex rule = sourceModel()->index(sourceRow, 0, sourceParent);
    return std::any_of(searchedRoles.cbegin(), searchedRoles.cend(), [&rule, this](int role) {
        return rule.data(role).toString().contains(m_searchText, Qt::CaseInsensitive);
    });
}

bool RuleFilterModel::lessThan(const QModelIndex &left, const QModelIndex &right) const
{
    const std::array comparisonsByPriority{
        compareAppNamesWithAnyAppLast(textOf(left, RuleListModel::AppNameRole),
                                      textOf(right, RuleListModel::AppNameRole)),
        QString::compare(textOf(left, RuleListModel::AppIdentityRole), textOf(right, RuleListModel::AppIdentityRole)),
        QString::localeAwareCompare(textOf(left, RuleListModel::NameRole), textOf(right, RuleListModel::NameRole)),
    };
    const auto *const deciding = std::find_if(comparisonsByPriority.cbegin(), comparisonsByPriority.cend(),
                                       [](int comparison) { return comparison != 0; });
    return deciding != comparisonsByPriority.cend() && *deciding < 0;
}
