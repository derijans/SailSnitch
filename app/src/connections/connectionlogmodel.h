#pragma once

#include "connection.h"

#include <QAbstractListModel>
#include <QVector>

class AppNames;

class ConnectionLogModel : public QAbstractListModel
{
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)

public:
    enum Role {
        TimeRole = Qt::UserRole + 1,
        ProtocolRole,
        DestinationRole,
        DestinationIpRole,
        DestinationPortRole,
        AppIdentityRole,
        AppNameRole,
        AppVerifiedRole,
        RuleNameRole,
        RuleActionRole,
    };
    Q_ENUM(Role)

    explicit ConnectionLogModel(AppNames &appNames, QObject *parent = nullptr);

    [[nodiscard]] int rowCount(const QModelIndex &parent = QModelIndex()) const override;
    [[nodiscard]] QVariant data(const QModelIndex &index, int role) const override;
    [[nodiscard]] QHash<int, QByteArray> roleNames() const override;

    [[nodiscard]] int count() const;
    void setEvents(const QVector<ConnectionEvent> &events);

signals:
    void countChanged();

private:
    struct Row {
        ConnectionEvent event;
        QString appName;
    };

    [[nodiscard]] QVector<ConnectionEvent> shownEvents() const;
    [[nodiscard]] Row rowFor(const ConnectionEvent &event) const;
    void insertNewest(const QVector<ConnectionEvent> &newestFirst);
    void matchOldestTo(const QVector<ConnectionEvent> &events);
    void replaceAll(const QVector<ConnectionEvent> &events);

    AppNames *m_appNames;
    QVector<Row> m_rows;
};
