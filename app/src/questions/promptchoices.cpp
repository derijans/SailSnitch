#include "promptchoices.h"

#include "answerjsonwriter.h"
#include "questionqueue.h"
#include "terms/ruleterms.h"

#include <QVariantMap>

#include <algorithm>

namespace {

const QString onceDuration = QStringLiteral("once");
const QStringList durationsOutlivingProcess{QStringLiteral("until restart"), QStringLiteral("always")};
const QString allowAction = QStringLiteral("allow");
const QString alwaysDuration = QStringLiteral("always");
const QString keyField = QStringLiteral("key");

bool hasKey(const QVariantList &terms, const QString &key)
{
    return std::any_of(terms.cbegin(), terms.cend(),
                       [&key](const QVariant &term) { return term.toMap().value(keyField).toString() == key; });
}

}

PromptChoices::PromptChoices(const QuestionQueue &questions, const RuleTerms &terms, QObject *parent)
    : QObject(parent)
    , m_questions(&questions)
    , m_actions(terms.ruleActions())
    , m_durationTerms(terms.answerDurations())
    , m_action(m_defaults.action)
    , m_duration(m_defaults.duration)
{
}

QVariantList PromptChoices::actions() const
{
    return m_actions;
}

QVariantList PromptChoices::durations() const
{
    QVariantList durations;
    for (const QVariant &term : m_durationTerms) {
        QVariantMap duration = term.toMap();
        duration.insert(QStringLiteral("enabled"), durationAllowed(duration.value(keyField).toString()));
        durations.append(duration);
    }
    return durations;
}

QVariantList PromptChoices::targets() const
{
    QVariantList targets;
    for (const TargetChoice &target : m_targets) {
        targets.append(QVariantMap{
            {QStringLiteral("text"), target.text},
            {QStringLiteral("coversAllApps"), target.coversAllApps},
        });
    }
    return targets;
}

QVariantList PromptChoices::fields() const
{
    QVariantList fields;
    for (const FieldChoice &field : m_fields) {
        fields.append(QVariantMap{
            {keyField, field.field},
            {QStringLiteral("text"), field.text},
            {QStringLiteral("enabled"), field.field != selectedTarget().target},
        });
    }
    return fields;
}

QString PromptChoices::action() const
{
    return m_action;
}

QString PromptChoices::duration() const
{
    return m_duration;
}

int PromptChoices::targetIndex() const
{
    return m_targetIndex;
}

QStringList PromptChoices::checkedFields() const
{
    return m_checkedFields;
}

bool PromptChoices::coversAllApps() const
{
    return selectedTarget().coversAllApps;
}

bool PromptChoices::needsConfirmation() const
{
    return coversAllApps() && m_action == allowAction && m_duration == alwaysDuration;
}

void PromptChoices::setAction(const QString &action)
{
    if (action == m_action || !hasKey(m_actions, action)) {
        return;
    }
    m_action = action;
    emit changed();
}

void PromptChoices::setDuration(const QString &duration)
{
    if (duration == m_duration || !hasKey(m_durationTerms, duration) || !durationAllowed(duration)) {
        return;
    }
    m_duration = duration;
    emit changed();
}

void PromptChoices::setTargetIndex(int targetIndex)
{
    if (targetIndex == m_targetIndex || targetIndex < 0 || targetIndex >= m_targets.size()) {
        return;
    }
    m_targetIndex = targetIndex;
    keepSelectionConsistent();
    emit changed();
}

void PromptChoices::setFieldChecked(const QString &field, bool checked)
{
    if (!offersField(field) || m_checkedFields.contains(field) == checked) {
        return;
    }
    if (checked) {
        m_checkedFields.append(field);
    } else {
        m_checkedFields.removeAll(field);
    }
    keepSelectionConsistent();
    emit changed();
}

void PromptChoices::answer()
{
    if (m_token.isEmpty()) {
        return;
    }
    const TargetChoice &target = selectedTarget();
    const PromptAnswer answer{m_action, m_duration, target.target, target.domain, m_checkedFields};
    emit answerRequested(m_token, QString::fromUtf8(AnswerJsonWriter::write(answer)));
}

void PromptChoices::showCurrentQuestion()
{
    const auto question = m_questions->currentQuestion();
    const QString token = question ? question->token : QString();
    if (token == m_token) {
        return;
    }
    m_token = token;
    m_targets = question ? PromptTargets::forQuestion(*question) : QVector<TargetChoice>();
    m_fields = question ? PromptFields::forConnection(question->details.connection) : QVector<FieldChoice>();
    resetSelection();
    emit changed();
}

const TargetChoice &PromptChoices::selectedTarget() const
{
    static const TargetChoice noTarget;
    return m_targets.isEmpty() ? noTarget : m_targets.at(m_targetIndex);
}

bool PromptChoices::selectsProcess() const
{
    return selectedTarget().target == PromptTargets::processTarget ||
           m_checkedFields.contains(PromptTargets::processTarget);
}

bool PromptChoices::durationAllowed(const QString &duration) const
{
    return !selectsProcess() || !durationsOutlivingProcess.contains(duration);
}

bool PromptChoices::offersField(const QString &field) const
{
    return std::any_of(m_fields.cbegin(), m_fields.cend(),
                       [&field](const FieldChoice &choice) { return choice.field == field; });
}

void PromptChoices::setDefaults(const PromptDefaults &defaults)
{
    m_defaults = defaults;
}

void PromptChoices::resetSelection()
{
    m_action = hasKey(m_actions, m_defaults.action) ? m_defaults.action : PromptDefaults{}.action;
    m_duration = hasKey(m_durationTerms, m_defaults.duration) ? m_defaults.duration : onceDuration;
    m_targetIndex = std::max(0, indexOfTarget(m_defaults.target));
    m_checkedFields.clear();
    for (const QString &field : m_defaults.alsoMatch) {
        if (offersField(field)) {
            m_checkedFields.append(field);
        }
    }
    keepSelectionConsistent();
}

int PromptChoices::indexOfTarget(const QString &target) const
{
    const auto *const found = std::find_if(m_targets.cbegin(), m_targets.cend(),
                                    [&target](const TargetChoice &choice) { return choice.target == target; });
    return found == m_targets.cend() ? -1 : static_cast<int>(std::distance(m_targets.cbegin(), found));
}

void PromptChoices::keepSelectionConsistent()
{
    m_checkedFields.removeAll(selectedTarget().target);
    if (!durationAllowed(m_duration)) {
        m_duration = onceDuration;
    }
}
