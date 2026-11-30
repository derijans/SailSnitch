#pragma once

#include "agent/agentclient.h"
#include "apps/appnames.h"
#include "connections/connectionlogmodel.h"
#include "rules/rulefiltermodel.h"
#include "rules/rulelistmodel.h"
#include "service/appservice.h"

#include <QObject>

class Backend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(AgentClient *agent READ agent CONSTANT)
    Q_PROPERTY(RuleFilterModel *rules READ rules CONSTANT)
    Q_PROPERTY(ConnectionLogModel *connections READ connections CONSTANT)

public:
    explicit Backend(const QDBusConnection &bus, QObject *parent = nullptr);

    AgentClient *agent();
    RuleFilterModel *rules();
    ConnectionLogModel *connections();

    bool publishAppService(const QDBusConnection &bus);

private:
    AppNames m_appNames;
    AgentClient m_agent;
    RuleListModel m_ruleList;
    RuleFilterModel m_rules;
    ConnectionLogModel m_connections;
    AppService m_appService;
};
