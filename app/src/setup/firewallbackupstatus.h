#pragma once

#include "chaindifferencemodel.h"
#include "firewallreport.h"

#include <QDateTime>
#include <QObject>

class FirewallBackupStatus : public QObject
{
    Q_OBJECT
    Q_PROPERTY(State state READ state NOTIFY changed)
    Q_PROPERTY(bool ready READ ready NOTIFY changed)
    Q_PROPERTY(bool restartNeeded READ restartNeeded NOTIFY changed)
    Q_PROPERTY(bool busy READ busy NOTIFY changed)
    Q_PROPERTY(QString problem READ problem NOTIFY changed)
    Q_PROPERTY(bool hasBackup READ hasBackup NOTIFY changed)
    Q_PROPERTY(QDateTime backupSavedAt READ backupSavedAt NOTIFY changed)
    Q_PROPERTY(QString backupOsVersion READ backupOsVersion NOTIFY changed)
    Q_PROPERTY(int sailSnitchEntries READ sailSnitchEntries NOTIFY changed)
    Q_PROPERTY(bool matchesBackup READ matchesBackup NOTIFY changed)
    Q_PROPERTY(bool canRestore READ canRestore NOTIFY changed)
    Q_PROPERTY(ChainDifferenceModel *differences READ differences CONSTANT)

public:
    enum State {
        Loading,
        RestartNeeded,
        Unavailable,
        Ready,
    };
    Q_ENUM(State)

    explicit FirewallBackupStatus(QObject *parent = nullptr);

    [[nodiscard]] State state() const;
    [[nodiscard]] bool ready() const;
    [[nodiscard]] bool restartNeeded() const;
    [[nodiscard]] bool busy() const;
    [[nodiscard]] QString problem() const;
    [[nodiscard]] bool hasBackup() const;
    [[nodiscard]] QDateTime backupSavedAt() const;
    [[nodiscard]] QString backupOsVersion() const;
    [[nodiscard]] int sailSnitchEntries() const;
    [[nodiscard]] bool matchesBackup() const;
    [[nodiscard]] bool canRestore() const;
    ChainDifferenceModel *differences();

    Q_INVOKABLE void refresh();
    Q_INVOKABLE void removeSailSnitch();
    Q_INVOKABLE void restoreBackup();

    void applyReport(const FirewallReport &report);
    void showAgentMissing();
    void showProblem(const QString &problem);

signals:
    void changed();
    void refreshRequested();
    void removeRequested();
    void restoreRequested();

private:
    bool startRequest();

    State m_state = Loading;
    bool m_busy = false;
    QString m_problem;
    FirewallReport m_report;
    ChainDifferenceModel m_differences;
};
