#pragma once

#include "rule.h"

#include <QAbstractListModel>
#include <QVector>

#include <optional>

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
        ExpiresAtRole,
    };
    Q_ENUM(Role)

    explicit RuleListModel(AppNames &appNames, QObject *parent = nullptr);

    [[nodiscard]] int rowCount(const QModelIndex &parent = QModelIndex()) const override;
    [[nodiscard]] QVariant data(const QModelIndex &index, int role) const override;
    [[nodiscard]] QHash<int, QByteArray> roleNames() const override;

    [[nodiscard]] int count() const;
    [[nodiscard]] std::optional<Rule> find(const QString &name) const;
    void setRules(const QVector<Rule> &rules);

signals:
    void countChanged();

private:
    struct Row {
        Rule rule;
        QString appName;
    };

    [[nodiscard]] Row rowFor(const Rule &rule) const;
    [[nodiscard]] int rowOf(const QString &name) const;
    void removeRowsMissingFrom(const QVector<Rule> &rules);
    void updateOrAppend(const Rule &rule);

    AppNames *m_appNames;
    QVector<Row> m_rows;
};
