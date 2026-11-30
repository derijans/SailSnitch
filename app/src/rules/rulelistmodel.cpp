#include "rulelistmodel.h"

#include "apps/appnames.h"
#include "ruleduration.h"

#include <algorithm>

RuleListModel::RuleListModel(AppNames &appNames, QObject *parent)
    : QAbstractListModel(parent)
    , m_appNames(&appNames)
{
}

int RuleListModel::rowCount(const QModelIndex &parent) const
{
    return parent.isValid() ? 0 : m_rows.size();
}

QVariant RuleListModel::data(const QModelIndex &index, int role) const
{
    if (!index.isValid() || index.model() != this || index.row() >= m_rows.size()) {
        return {};
    }
    const Row &row = m_rows.at(index.row());
    switch (role) {
    case NameRole:
        return row.rule.name;
    case DescriptionRole:
        return row.rule.description;
    case ActionRole:
        return row.rule.action;
    case DurationRole:
        return row.rule.duration;
    case EnabledRole:
        return row.rule.enabled;
    case AppIdentityRole:
        return row.rule.appIdentity;
    case AppNameRole:
        return row.appName;
    case DestinationRole:
        return row.rule.destination;
    case ExpiresAtRole:
        return RuleDuration::expiry(row.rule.created, row.rule.duration);
    default:
        return {};
    }
}

QHash<int, QByteArray> RuleListModel::roleNames() const
{
    return {
        {NameRole, "name"},
        {DescriptionRole, "description"},
        {ActionRole, "action"},
        {DurationRole, "duration"},
        {EnabledRole, "enabled"},
        {AppIdentityRole, "appIdentity"},
        {AppNameRole, "appName"},
        {DestinationRole, "destination"},
        {ExpiresAtRole, "expiresAt"},
    };
}

int RuleListModel::count() const
{
    return m_rows.size();
}


std::optional<Rule> RuleListModel::find(const QString &name) const
{
    const int row = rowOf(name);
    if (row < 0) {
        return std::nullopt;
    }
    return m_rows.at(row).rule;
}

void RuleListModel::setRules(const QVector<Rule> &rules)
{
    const int previousCount = count();
    removeRowsMissingFrom(rules);
    for (const Rule &rule : rules) {
        updateOrAppend(rule);
    }
    if (count() != previousCount) {
        emit countChanged();
    }
}

RuleListModel::Row RuleListModel::rowFor(const Rule &rule) const
{
    return {rule, rule.appIdentity.isEmpty() ? QString() : m_appNames->displayName(rule.appIdentity)};
}

int RuleListModel::rowOf(const QString &name) const
{
    const auto *const found =
        std::find_if(m_rows.cbegin(), m_rows.cend(), [&name](const Row &row) { return row.rule.name == name; });
    return found == m_rows.cend() ? -1 : static_cast<int>(std::distance(m_rows.cbegin(), found));
}

void RuleListModel::removeRowsMissingFrom(const QVector<Rule> &rules)
{
    for (int row = m_rows.size() - 1; row >= 0; --row) {
        const QString &name = m_rows.at(row).rule.name;
        const bool kept =
            std::any_of(rules.cbegin(), rules.cend(), [&name](const Rule &rule) { return rule.name == name; });
        if (!kept) {
            beginRemoveRows(QModelIndex(), row, row);
            m_rows.remove(row);
            endRemoveRows();
        }
    }
}

void RuleListModel::updateOrAppend(const Rule &rule)
{
    const int row = rowOf(rule.name);
    if (row < 0) {
        beginInsertRows(QModelIndex(), m_rows.size(), m_rows.size());
        m_rows.append(rowFor(rule));
        endInsertRows();
        return;
    }
    if (m_rows.at(row).rule != rule) {
        m_rows[row] = rowFor(rule);
        emit dataChanged(index(row), index(row));
    }
}
