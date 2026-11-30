#include "ruleeditor.h"

#include "operatorsummary.h"
#include "ruleappstate.h"
#include "rulejson.h"
#include "rulelistmodel.h"
#include "rulematchcheck.h"

RuleEditor::RuleEditor(const RuleListModel &rules, QObject *parent)
    : QObject(parent)
    , m_rules(&rules)
{
}

QString RuleEditor::name() const
{
    return m_rule.name;
}

QString RuleEditor::appIdentity() const
{
    return m_loadedMatch ? m_loadedMatch->appOperator.value(QLatin1String("data")).toString() : m_rule.appIdentity;
}

QString RuleEditor::appState() const
{
    if (!m_loadedMatch) {
        return {};
    }
    return RuleAppState::describe(m_loadedMatch->appOperator);
}

bool RuleEditor::matchEditable() const
{
    return m_loadedMatch.has_value();
}

QString RuleEditor::operatorSummary() const
{
    return OperatorSummary::describe(m_rule.ruleOperator);
}

QString RuleEditor::problem() const
{
    return m_loadedMatch ? RuleMatchCheck::problemWith(editedMatch()) : QString();
}

bool RuleEditor::load(const QString &name)
{
    const auto rule = m_rules->find(name);
    if (!rule) {
        return false;
    }
    m_rule = *rule;
    m_loadedMatch = RuleMatch::fromOperator(m_rule.ruleOperator);
    loadEditableFields();
    emit loaded();
    emit edited();
    return true;
}

void RuleEditor::save()
{
    if (m_rule.name.isEmpty() || !problem().isEmpty()) {
        return;
    }
    emit saveRequested(QString::fromUtf8(RuleJson::toJson(editedRule())));
}

void RuleEditor::remove()
{
    if (!m_rule.name.isEmpty()) {
        emit deleteRequested(m_rule.name);
    }
}

void RuleEditor::loadEditableFields()
{
    m_description = m_rule.description;
    m_action = m_rule.action;
    m_duration = m_rule.duration;
    m_enabled = m_rule.enabled;
    m_precedence = m_rule.precedence;
    m_nolog = m_rule.nolog;
    const RuleMatch match = m_loadedMatch.value_or(RuleMatch());
    m_host = match.host;
    m_address = match.address;
    m_port = match.port;
    m_protocol = match.protocol;
}

RuleMatch RuleEditor::editedMatch() const
{
    RuleMatch match;
    match.appOperator = m_loadedMatch ? m_loadedMatch->appOperator : QJsonObject();
    match.host = m_host.trimmed();
    match.address = m_address.trimmed();
    match.port = m_port.trimmed();
    match.protocol = m_protocol;
    return match;
}

Rule RuleEditor::editedRule() const
{
    Rule rule = m_rule;
    rule.description = m_description;
    rule.action = m_action;
    rule.duration = m_duration;
    rule.enabled = m_enabled;
    rule.precedence = m_precedence;
    rule.nolog = m_nolog;
    if (m_loadedMatch) {
        rule.ruleOperator = editedMatch().toOperator();
    }
    return rule;
}
