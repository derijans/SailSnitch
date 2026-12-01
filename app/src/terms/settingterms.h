#pragma once

#include <QObject>
#include <QVariantList>

class SettingTerms : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantList defaultTargets READ defaultTargets CONSTANT)
    Q_PROPERTY(QVariantList defaultFields READ defaultFields CONSTANT)
    Q_PROPERTY(QVariantList logLevels READ logLevels CONSTANT)

public:
    explicit SettingTerms(QObject *parent = nullptr);

    [[nodiscard]] QVariantList defaultTargets() const;
    [[nodiscard]] QVariantList defaultFields() const;
    [[nodiscard]] QVariantList logLevels() const;

private:
    QVariantList m_defaultTargets;
    QVariantList m_defaultFields;
    QVariantList m_logLevels;
};
