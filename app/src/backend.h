#pragma once

#include "agent/agentclient.h"
#include "apps/appicons.h"
#include "apps/appnames.h"
#include "connections/connectionlogmodel.h"
#include "questions/promptchoices.h"
#include "questions/questionqueue.h"
#include "rules/ruleeditor.h"
#include "rules/rulefiltermodel.h"
#include "rules/rulelistmodel.h"
#include "service/appservice.h"
#include "terms/ruleterms.h"

#include <QObject>

class Backend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(AgentClient *agent READ agent CONSTANT)
    Q_PROPERTY(RuleFilterModel *rules READ rules CONSTANT)
    Q_PROPERTY(RuleEditor *ruleEditor READ ruleEditor CONSTANT)
    Q_PROPERTY(ConnectionLogModel *connections READ connections CONSTANT)
    Q_PROPERTY(QuestionQueue *questions READ questions CONSTANT)
    Q_PROPERTY(PromptChoices *prompt READ prompt CONSTANT)
    Q_PROPERTY(RuleTerms *terms READ terms CONSTANT)

public:
    explicit Backend(const QDBusConnection &bus, QObject *parent = nullptr);

    AgentClient *agent();
    RuleFilterModel *rules();
    RuleEditor *ruleEditor();
    ConnectionLogModel *connections();
    QuestionQueue *questions();
    PromptChoices *prompt();
    RuleTerms *terms();

    bool publishAppService(const QDBusConnection &bus);

private:
    void connectRules();
    void connectQuestions();

    AppNames m_appNames;
    AppIcons m_appIcons;
    RuleTerms m_terms;
    AgentClient m_agent;
    RuleListModel m_ruleList;
    RuleFilterModel m_rules;
    RuleEditor m_ruleEditor;
    ConnectionLogModel m_connections;
    QuestionQueue m_questions;
    PromptChoices m_prompt;
    AppService m_appService;
};
