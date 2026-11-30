#include "connectionlogmodel.h"

#include "apps/appnames.h"
#include "eventhistory.h"

#include <utility>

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
    const auto newCount = EventHistory::newEventCount(shownEvents(), events);
    if (newCount) {
        insertNewest(events.mid(0, *newCount));
        matchOldestTo(events);
    } else {
        replaceAll(events);
    }
    if (count() != previousCount) {
        emit countChanged();
    }
}

QVector<ConnectionEvent> ConnectionLogModel::shownEvents() const
{
    QVector<ConnectionEvent> events;
    events.reserve(m_rows.size());
    for (const Row &row : m_rows) {
        events.append(row.event);
    }
    return events;
}

ConnectionLogModel::Row ConnectionLogModel::rowFor(const ConnectionEvent &event) const
{
    return {event, m_appNames->displayName(event.connection.appIdentity)};
}

void ConnectionLogModel::insertNewest(const QVector<ConnectionEvent> &newestFirst)
{
    if (newestFirst.isEmpty()) {
        return;
    }
    beginInsertRows(QModelIndex(), 0, newestFirst.size() - 1);
    QVector<Row> rows;
    rows.reserve(newestFirst.size() + m_rows.size());
    for (const ConnectionEvent &event : newestFirst) {
        rows.append(rowFor(event));
    }
    rows += m_rows;
    m_rows = std::move(rows);
    endInsertRows();
}

void ConnectionLogModel::matchOldestTo(const QVector<ConnectionEvent> &events)
{
    if (m_rows.size() > events.size()) {
        beginRemoveRows(QModelIndex(), events.size(), m_rows.size() - 1);
        m_rows.resize(events.size());
        endRemoveRows();
    } else if (m_rows.size() < events.size()) {
        beginInsertRows(QModelIndex(), m_rows.size(), events.size() - 1);
        for (int index = m_rows.size(); index < events.size(); ++index) {
            m_rows.append(rowFor(events.at(index)));
        }
        endInsertRows();
    }
}

void ConnectionLogModel::replaceAll(const QVector<ConnectionEvent> &events)
{
    beginResetModel();
    m_rows.clear();
    m_rows.reserve(events.size());
    for (const ConnectionEvent &event : events) {
        m_rows.append(rowFor(event));
    }
    endResetModel();
}
