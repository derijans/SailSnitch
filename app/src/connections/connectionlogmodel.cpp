#include "connectionlogmodel.h"

#include "apps/appnames.h"

namespace {

QString destinationOf(const Connection &connection)
{
    return connection.destinationHost.isEmpty() ? connection.destinationIp : connection.destinationHost;
}

}

ConnectionLogModel::ConnectionLogModel(AppNames &appNames, QObject *parent)
    : QAbstractListModel(parent)
    , m_appNames(&appNames)
{
}

int ConnectionLogModel::rowCount(const QModelIndex &parent) const
{
    return parent.isValid() ? 0 : m_rows.size();
}

QVariant ConnectionLogModel::data(const QModelIndex &index, int role) const
{
    if (!index.isValid() || index.model() != this || index.row() >= m_rows.size()) {
        return {};
    }
    const Row &row = m_rows.at(index.row());
    const Connection &connection = row.event.connection;
    switch (role) {
    case TimeRole:
        return row.event.time;
    case ProtocolRole:
        return connection.protocol;
    case DestinationRole:
        return destinationOf(connection);
    case DestinationIpRole:
        return connection.destinationIp;
    case DestinationPortRole:
        return connection.destinationPort;
    case AppIdentityRole:
        return connection.appIdentity;
    case AppNameRole:
        return row.appName;
    case AppVerifiedRole:
        return connection.appVerified;
    case RuleNameRole:
        return row.event.ruleName;
    case RuleActionRole:
        return row.event.ruleAction;
    default:
        return {};
    }
}

QHash<int, QByteArray> ConnectionLogModel::roleNames() const
{
    return {
        {TimeRole, "time"},
        {ProtocolRole, "protocol"},
        {DestinationRole, "destination"},
        {DestinationIpRole, "destinationIp"},
        {DestinationPortRole, "destinationPort"},
        {AppIdentityRole, "appIdentity"},
        {AppNameRole, "appName"},
        {AppVerifiedRole, "appVerified"},
        {RuleNameRole, "ruleName"},
        {RuleActionRole, "ruleAction"},
    };
}

int ConnectionLogModel::count() const
{
    return m_rows.size();
}

void ConnectionLogModel::setEvents(const QVector<ConnectionEvent> &events)
{
    const int previousCount = count();
    beginResetModel();
    m_rows.clear();
    m_rows.reserve(events.size());
    for (const ConnectionEvent &event : events) {
        m_rows.append({event, m_appNames->displayName(event.connection.appIdentity)});
    }
    endResetModel();
    if (count() != previousCount) {
        emit countChanged();
    }
}
