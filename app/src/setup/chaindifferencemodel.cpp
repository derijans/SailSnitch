#include "chaindifferencemodel.h"

#include "chaindifferencetext.h"

ChainDifferenceModel::ChainDifferenceModel(QObject *parent)
    : QAbstractListModel(parent)
{
}

int ChainDifferenceModel::rowCount(const QModelIndex &parent) const
{
    return parent.isValid() ? 0 : m_differences.size();
}

QVariant ChainDifferenceModel::data(const QModelIndex &index, int role) const
{
    if (!index.isValid() || index.model() != this || index.row() >= m_differences.size()) {
        return {};
    }
    const ChainDifference &difference = m_differences.at(index.row());
    switch (role) {
    case LocationRole:
        return ChainDifferenceText::location(difference);
    case DescriptionRole:
        return ChainDifferenceText::describe(difference);
    default:
        return {};
    }
}

QHash<int, QByteArray> ChainDifferenceModel::roleNames() const
{
    return {{LocationRole, "location"}, {DescriptionRole, "description"}};
}

void ChainDifferenceModel::setDifferences(const QVector<ChainDifference> &differences)
{
    beginResetModel();
    m_differences = differences;
    endResetModel();
}
