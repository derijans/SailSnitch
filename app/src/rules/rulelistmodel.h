#pragma once

#include "rule.h"

#include <QAbstractListModel>
#include <QVector>

class AppNames;

class RuleListModel : public QAbstractListModel
{
    Q_OBJECT
    Q_PROPERTY(int count READ count NOTIFY countChanged)

public:
    enum Role {
        NameRole = Qt::UserRole + 1,
        DescriptionRole,
        ActionRole,
        DurationRole,
        EnabledRole,
        AppIdentityRole,
        AppNameRole,
        DestinationRole,
    };
    Q_ENUM(Role)

    explicit RuleListModel(AppNames &appNames, QObject *parent = nullptr);

    [[nodiscard]] int rowCount(const QModelIndex &parent = QModelIndex()) const override;
    [[nodiscard]] QVariant data(const QModelIndex &index, int role) const override;
    [[nodiscard]] QHash<int, QByteArray> roleNames() const override;

    [[nodiscard]] int count() const;
    void setRules(const QVector<Rule> &rules);

signals:
    void countChanged();

private:
    struct Row {
        Rule rule;
        QString appName;
    };

    AppNames *m_appNames;
    QVector<Row> m_rows;
};
