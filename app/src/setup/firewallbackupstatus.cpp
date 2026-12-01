#include "firewallbackupstatus.h"

FirewallBackupStatus::FirewallBackupStatus(QObject *parent)
    : QObject(parent)
{
}

FirewallBackupStatus::State FirewallBackupStatus::state() const
{
    return m_state;
}

bool FirewallBackupStatus::ready() const
{
    return m_state == Ready;
}

bool FirewallBackupStatus::restartNeeded() const
{
    return m_state == RestartNeeded;
}

bool FirewallBackupStatus::busy() const
{
    return m_busy;
}

QString FirewallBackupStatus::problem() const
{
    return m_problem;
}

bool FirewallBackupStatus::hasBackup() const
{
    return m_report.hasBackup;
}

QDateTime FirewallBackupStatus::backupSavedAt() const
{
    return m_report.backupSavedAt;
}

QString FirewallBackupStatus::backupOsVersion() const
{
    return m_report.backupOsVersion;
}

int FirewallBackupStatus::sailSnitchEntries() const
{
    return m_report.sailSnitchEntries;
}

bool FirewallBackupStatus::matchesBackup() const
{
    return m_report.hasBackup && m_report.differences.isEmpty();
}

bool FirewallBackupStatus::canRestore() const
{
    return ready() && !m_busy && m_report.hasBackup && !m_report.intercepting && m_report.sailSnitchEntries == 0;
}

ChainDifferenceModel *FirewallBackupStatus::differences()
{
    return &m_differences;
}

void FirewallBackupStatus::refresh()
{
    if (startRequest()) {
        emit refreshRequested();
    }
}

void FirewallBackupStatus::removeSailSnitch()
{
    if (ready() && startRequest()) {
        emit removeRequested();
    }
}

void FirewallBackupStatus::restoreBackup()
{
    if (canRestore() && startRequest()) {
        emit restoreRequested();
    }
}

void FirewallBackupStatus::applyReport(const FirewallReport &report)
{
    m_report = report;
    m_differences.setDifferences(report.differences);
    m_state = Ready;
    m_busy = false;
    m_problem.clear();
    emit changed();
}

void FirewallBackupStatus::showAgentMissing()
{
    m_state = RestartNeeded;
    m_busy = false;
    m_problem.clear();
    emit changed();
}

void FirewallBackupStatus::showProblem(const QString &problem)
{
    if (!ready()) {
        m_state = Unavailable;
    }
    m_busy = false;
    m_problem = problem;
    emit changed();
}

bool FirewallBackupStatus::startRequest()
{
    if (m_busy) {
        return false;
    }
    m_busy = true;
    emit changed();
    return true;
}
