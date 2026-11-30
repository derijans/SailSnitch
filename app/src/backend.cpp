#include "backend.h"

Backend::Backend(const QDBusConnection &bus, QObject *parent)
    : QObject(parent)
    , m_agent(bus)
    , m_ruleList(m_appNames)
    , m_connections(m_appNames)
{
    m_rules.setSourceModel(&m_ruleList);
    connect(&m_agent, &AgentClient::rulesListed, &m_ruleList, &RuleListModel::setRules);
    connect(&m_agent, &AgentClient::rulesChanged, &m_agent, &AgentClient::listRules);
    connect(&m_agent, &AgentClient::connectionsListed, &m_connections, &ConnectionLogModel::setEvents);
    connect(&m_appService, &AppService::questionRequested, &m_agent, &AgentClient::pendingQuestion);
}

AgentClient *Backend::agent()
{
    return &m_agent;
}

RuleFilterModel *Backend::rules()
{
    return &m_rules;
}

ConnectionLogModel *Backend::connections()
{
    return &m_connections;
}

bool Backend::publishAppService(const QDBusConnection &bus)
{
    return m_appService.publish(bus);
}
