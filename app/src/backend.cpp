#include "backend.h"

Backend::Backend(const QDBusConnection &bus, QObject *parent)
    : QObject(parent)
    , m_agent(bus)
    , m_settingsClient(bus)
    , m_ruleList(m_appNames)
    , m_ruleEditor(m_ruleList)
    , m_connections(m_appNames)
    , m_questions(m_appNames, m_appIcons)
    , m_prompt(m_questions, m_terms)
    , m_firewallBackupClient(bus)
    , m_setup(SetupProgress::standardFilePath())
{
    m_rules.setSourceModel(&m_ruleList);
    connectRules();
    connectQuestions();
    connectSettings();
    connectFirewallBackup();
    connect(&m_agent, &AgentClient::connectionsListed, &m_connections, &ConnectionLogModel::setEvents);
    m_settingsClient.load();
}

void Backend::connectRules()
{
    connect(&m_agent, &AgentClient::rulesListed, &m_ruleList, &RuleListModel::setRules);
    connect(&m_agent, &AgentClient::rulesChanged, &m_agent, &AgentClient::listRules);
    connect(&m_ruleEditor, &RuleEditor::saveRequested, &m_agent, &AgentClient::setRule);
    connect(&m_ruleEditor, &RuleEditor::deleteRequested, &m_agent, &AgentClient::deleteRule);
}

void Backend::connectQuestions()
{
    connect(&m_appService, &AppService::questionRequested, &m_agent, &AgentClient::questionDetails);
    connect(&m_agent, &AgentClient::questionAsked, &m_agent, &AgentClient::questionDetails);
    connect(&m_agent, &AgentClient::questionReceived, &m_questions, &QuestionQueue::add);
    connect(&m_agent, &AgentClient::questionAnswered, &m_questions, &QuestionQueue::remove);
    connect(&m_agent, &AgentClient::questionExpired, &m_questions, &QuestionQueue::remove);
    connect(&m_questions, &QuestionQueue::currentChanged, &m_prompt, &PromptChoices::showCurrentQuestion);
    connect(&m_prompt, &PromptChoices::answerRequested, &m_agent, &AgentClient::answerRule);
}

void Backend::connectSettings()
{
    connect(&m_settingsClient, &SettingsClient::settingsLoaded, &m_promptSettings, &PromptSettings::apply);
    connect(&m_settingsClient, &SettingsClient::settingsLoaded, &m_daemonSettings, &DaemonSettingsModel::apply);
    connect(&m_settingsClient, &SettingsClient::errorOccurred, &m_agent, &AgentClient::errorOccurred);
    connect(&m_promptSettings, &PromptSettings::defaultsLoaded, &m_prompt, &PromptChoices::setDefaults);
    connect(&m_promptSettings, &PromptSettings::defaultsChangeRequested, &m_settingsClient,
            &SettingsClient::setPromptDefaults);
    connect(&m_promptSettings, &PromptSettings::timeoutChangeRequested, &m_settingsClient,
            &SettingsClient::setPromptTimeout);
    connect(&m_promptSettings, &PromptSettings::quietPeriodChangeRequested, &m_settingsClient,
            &SettingsClient::setQuietPeriod);
    connect(&m_daemonSettings, &DaemonSettingsModel::defaultActionChangeRequested, &m_settingsClient,
            &SettingsClient::setDefaultAction);
    connect(&m_daemonSettings, &DaemonSettingsModel::logLevelChangeRequested, &m_settingsClient,
            &SettingsClient::setLogLevel);
    connect(&m_daemonSettings, &DaemonSettingsModel::interceptionChangeRequested, &m_settingsClient,
            &SettingsClient::setInterception);
}

void Backend::connectFirewallBackup()
{
    connect(&m_firewallBackup, &FirewallBackupStatus::refreshRequested, &m_firewallBackupClient,
            &FirewallBackupClient::loadStatus);
    connect(&m_firewallBackup, &FirewallBackupStatus::removeRequested, &m_firewallBackupClient,
            &FirewallBackupClient::removeSailSnitch);
    connect(&m_firewallBackup, &FirewallBackupStatus::restoreRequested, &m_firewallBackupClient,
            &FirewallBackupClient::restoreBackup);
    connect(&m_firewallBackupClient, &FirewallBackupClient::reportReceived, &m_firewallBackup,
            &FirewallBackupStatus::applyReport);
    connect(&m_firewallBackupClient, &FirewallBackupClient::agentMissing, &m_firewallBackup,
            &FirewallBackupStatus::showAgentMissing);
    connect(&m_firewallBackupClient, &FirewallBackupClient::errorOccurred, &m_firewallBackup,
            &FirewallBackupStatus::showProblem);
}

AgentClient *Backend::agent()
{
    return &m_agent;
}

RuleFilterModel *Backend::rules()
{
    return &m_rules;
}

RuleEditor *Backend::ruleEditor()
{
    return &m_ruleEditor;
}

ConnectionLogModel *Backend::connections()
{
    return &m_connections;
}

QuestionQueue *Backend::questions()
{
    return &m_questions;
}

RuleTerms *Backend::terms()
{
    return &m_terms;
}

bool Backend::publishAppService(const QDBusConnection &bus)
{
    return m_appService.publish(bus);
}

PromptChoices *Backend::prompt()
{
    return &m_prompt;
}

PromptSettings *Backend::promptSettings()
{
    return &m_promptSettings;
}

DaemonSettingsModel *Backend::daemonSettings()
{
    return &m_daemonSettings;
}

SettingTerms *Backend::settingTerms()
{
    return &m_settingTerms;
}

FirewallBackupStatus *Backend::firewallBackup()
{
    return &m_firewallBackup;
}

SetupProgress *Backend::setup()
{
    return &m_setup;
}
