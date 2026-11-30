#pragma once

#include <QSortFilterProxyModel>

class RuleFilterModel : public QSortFilterProxyModel
{
    Q_OBJECT
    Q_PROPERTY(QString searchText READ searchText WRITE setSearchText NOTIFY searchTextChanged)

public:
    explicit RuleFilterModel(QObject *parent = nullptr);

    [[nodiscard]] QString searchText() const;
    void setSearchText(const QString &searchText);

signals:
    void searchTextChanged();

protected:
    [[nodiscard]] bool filterAcceptsRow(int sourceRow, const QModelIndex &sourceParent) const override;

private:
    QString m_searchText;
};
