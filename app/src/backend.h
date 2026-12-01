#pragma once

#include "agent/agentclient.h"
#include "agent/firewallbackupclient.h"
#include "agent/settingsclient.h"
#include "apps/appicons.h"
#include "apps/appnames.h"
#include "connections/connectionlogmodel.h"
#include "questions/promptchoices.h"
#include "questions/questionqueue.h"
#include "rules/ruleeditor.h"
#include "rules/rulefiltermodel.h"
#include "rules/rulelistmodel.h"
#include "service/appservice.h"
#include "settings/daemonsettingsmodel.h"
#include "settings/promptsettings.h"
#include "setup/firewallbackupstatus.h"
#include "setup/setupprogress.h"
#include "terms/ruleterms.h"
#include "terms/settingterms.h"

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
    Q_PROPERTY(PromptSettings *promptSettings READ promptSettings CONSTANT)
    Q_PROPERTY(DaemonSettingsModel *daemonSettings READ daemonSettings CONSTANT)
    Q_PROPERTY(SettingTerms *settingTerms READ settingTerms CONSTANT)
    Q_PROPERTY(FirewallBackupStatus *firewallBackup READ firewallBackup CONSTANT)
    Q_PROPERTY(SetupProgress *setup READ setup CONSTANT)

public:
    explicit Backend(const QDBusConnection &bus, QObject *parent = nullptr);

    AgentClient *agent();
    RuleFilterModel *rules();
    RuleEditor *ruleEditor();
    ConnectionLogModel *connections();
    QuestionQueue *questions();
    PromptChoices *prompt();
    RuleTerms *terms();
    PromptSettings *promptSettings();
    DaemonSettingsModel *daemonSettings();
    SettingTerms *settingTerms();
    FirewallBackupStatus *firewallBackup();
    SetupProgress *setup();

    bool publishAppService(const QDBusConnection &bus);

private:
    void connectRules();
    void connectQuestions();
    void connectSettings();
    void connectFirewallBackup();

    AppNames m_appNames;
    AppIcons m_appIcons;
    RuleTerms m_terms;
    SettingTerms m_settingTerms;
    AgentClient m_agent;
    SettingsClient m_settingsClient;
    RuleListModel m_ruleList;
    RuleFilterModel m_rules;
    RuleEditor m_ruleEditor;
    ConnectionLogModel m_connections;
    QuestionQueue m_questions;
    PromptChoices m_prompt;
    PromptSettings m_promptSettings;
    DaemonSettingsModel m_daemonSettings;
    FirewallBackupClient m_firewallBackupClient;
    FirewallBackupStatus m_firewallBackup;
    SetupProgress m_setup;
    AppService m_appService;
};
