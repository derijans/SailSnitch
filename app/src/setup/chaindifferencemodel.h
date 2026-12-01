#pragma once

#include "firewallreport.h"

#include <QAbstractListModel>

class ChainDifferenceModel : public QAbstractListModel
{
    Q_OBJECT

public:
    enum Role {
        LocationRole = Qt::UserRole + 1,
        DescriptionRole,
    };
    Q_ENUM(Role)

    explicit ChainDifferenceModel(QObject *parent = nullptr);

    [[nodiscard]] int rowCount(const QModelIndex &parent = QModelIndex()) const override;
    [[nodiscard]] QVariant data(const QModelIndex &index, int role) const override;
    [[nodiscard]] QHash<int, QByteArray> roleNames() const override;

    void setDifferences(const QVector<ChainDifference> &differences);

private:
    QVector<ChainDifference> m_differences;
};
