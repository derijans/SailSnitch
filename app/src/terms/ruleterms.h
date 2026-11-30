#pragma once

#include <QHash>
#include <QObject>
#include <QVariantList>

class RuleTerms : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantList answerDurations READ answerDurations CONSTANT)
    Q_PROPERTY(QVariantList ruleActions READ ruleActions CONSTANT)
    Q_PROPERTY(QVariantList ruleDurations READ ruleDurations CONSTANT)
    Q_PROPERTY(QVariantList protocols READ protocols CONSTANT)

public:
    explicit RuleTerms(QObject *parent = nullptr);

    [[nodiscard]] QVariantList answerDurations() const;
    [[nodiscard]] QVariantList ruleActions() const;
    [[nodiscard]] QVariantList ruleDurations() const;
    [[nodiscard]] QVariantList protocols() const;

    Q_INVOKABLE [[nodiscard]] QString actionText(const QString &action) const;
    Q_INVOKABLE [[nodiscard]] QString durationText(const QString &duration) const;

private:
    QVariantList m_answerDurations;
    QVariantList m_ruleActions;
    QVariantList m_ruleDurations;
    QVariantList m_protocols;
    QHash<QString, QString> m_actionTexts;
    QHash<QString, QString> m_durationTexts;
};
