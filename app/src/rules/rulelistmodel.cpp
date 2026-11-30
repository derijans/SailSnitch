#include "rulelistmodel.h"

#include "apps/appnames.h"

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
    };
}

int RuleListModel::count() const
{
    return m_rows.size();
}

void RuleListModel::setRules(const QVector<Rule> &rules)
{
    const int previousCount = count();
    beginResetModel();
    m_rows.clear();
    m_rows.reserve(rules.size());
    for (const Rule &rule : rules) {
        m_rows.append({rule, rule.appIdentity.isEmpty() ? QString() : m_appNames->displayName(rule.appIdentity)});
    }
    endResetModel();
    if (count() != previousCount) {
        emit countChanged();
    }
}
