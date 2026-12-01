#include "firewallbackupclient.h"

#include "agentcall.h"
#include "agenterrors.h"

#include <QDBusError>
#include <QDBusMessage>

#include <utility>

namespace {

constexpr int statusTimeoutMs = 25000;
constexpr int removeTimeoutMs = 30000;
constexpr int restoreTimeoutMs = 60000;

}

FirewallBackupClient::FirewallBackupClient(QDBusConnection bus, QObject *parent)
    : QObject(parent)
    , m_bus(std::move(bus))
{
}

void FirewallBackupClient::loadStatus()
{
    ask(QStringLiteral("FirewallBackupStatus"), statusTimeoutMs);
}

void FirewallBackupClient::removeSailSnitch()
{
    ask(QStringLiteral("RemoveFromFirewall"), removeTimeoutMs);
}

void FirewallBackupClient::restoreBackup()
{
    ask(QStringLiteral("RestoreFirewallBackup"), restoreTimeoutMs);
}

void FirewallBackupClient::ask(const QString &method, int timeoutMs)
{
    const auto onReply = [this](const QDBusMessage &reply) {
        const auto parsed = FirewallReportJson::parse(AgentCall::firstStringArgument(reply));
        if (!parsed) {
            emit errorOccurred(tr("The SailSnitch agent sent a firewall report the app cannot read."));
            return;
        }
        emit reportReceived(*parsed);
    };
    AgentCall::call(m_bus, this, method, {}, onReply, [this](const QDBusError &error) { report(error); }, timeoutMs);
}

void FirewallBackupClient::report(const QDBusError &error)
{
    if (error.type() == QDBusError::ServiceUnknown) {
        emit agentMissing();
        return;
    }
    emit errorOccurred(AgentErrors::describe(error));
}
