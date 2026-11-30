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

}

RuleFilterModel::RuleFilterModel(QObject *parent)
    : QSortFilterProxyModel(parent)
{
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
