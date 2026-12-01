#pragma once

#include "promptfields.h"
#include "prompttargets.h"
#include "settings/agentsettings.h"

#include <QObject>
#include <QStringList>
#include <QVariantList>
#include <QVector>

class QuestionQueue;
class RuleTerms;

class PromptChoices : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantList actions READ actions CONSTANT)
    Q_PROPERTY(QVariantList durations READ durations NOTIFY changed)
    Q_PROPERTY(QVariantList targets READ targets NOTIFY changed)
    Q_PROPERTY(QVariantList fields READ fields NOTIFY changed)
    Q_PROPERTY(QString action READ action WRITE setAction NOTIFY changed)
    Q_PROPERTY(QString duration READ duration WRITE setDuration NOTIFY changed)
    Q_PROPERTY(int targetIndex READ targetIndex WRITE setTargetIndex NOTIFY changed)
    Q_PROPERTY(QStringList checkedFields READ checkedFields NOTIFY changed)
    Q_PROPERTY(bool coversAllApps READ coversAllApps NOTIFY changed)
    Q_PROPERTY(bool needsConfirmation READ needsConfirmation NOTIFY changed)

public:
    PromptChoices(const QuestionQueue &questions, const RuleTerms &terms, QObject *parent = nullptr);

    [[nodiscard]] QVariantList actions() const;
    [[nodiscard]] QVariantList durations() const;
    [[nodiscard]] QVariantList targets() const;
    [[nodiscard]] QVariantList fields() const;
    [[nodiscard]] QString action() const;
    [[nodiscard]] QString duration() const;
    [[nodiscard]] int targetIndex() const;
    [[nodiscard]] QStringList checkedFields() const;
    [[nodiscard]] bool coversAllApps() const;
    [[nodiscard]] bool needsConfirmation() const;

    void setAction(const QString &action);
    void setDuration(const QString &duration);
    void setTargetIndex(int targetIndex);
    Q_INVOKABLE void setFieldChecked(const QString &field, bool checked);
    Q_INVOKABLE void answer();

    void showCurrentQuestion();
    void setDefaults(const PromptDefaults &defaults);

signals:
    void changed();
    void answerRequested(const QString &token, const QString &answerJson);

private:
    [[nodiscard]] const TargetChoice &selectedTarget() const;
    [[nodiscard]] bool selectsProcess() const;
    [[nodiscard]] bool durationAllowed(const QString &duration) const;
    [[nodiscard]] bool offersField(const QString &field) const;
    [[nodiscard]] int indexOfTarget(const QString &target) const;
    void resetSelection();
    void keepSelectionConsistent();

    const QuestionQueue *m_questions;
    PromptDefaults m_defaults;
    QVariantList m_actions;
    QVariantList m_durationTerms;
    QString m_token;
    QVector<TargetChoice> m_targets;
    QVector<FieldChoice> m_fields;
    QString m_action;
    QString m_duration;
    int m_targetIndex = 0;
    QStringList m_checkedFields;
};
