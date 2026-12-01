#pragma once

#include <QByteArray>
#include <QDateTime>
#include <QString>
#include <QVector>

#include <optional>

struct ChainCount {
    QString policy;
    int rules = 0;
};

struct ChainDifference {
    QString family;
    QString table;
    QString chain;
    bool nameHidden = false;
    std::optional<ChainCount> saved;
    std::optional<ChainCount> live;
};

struct FirewallReport {
    bool hasBackup = false;
    QDateTime backupSavedAt;
    QString backupOsVersion;
    bool intercepting = false;
    int sailSnitchEntries = 0;
    QVector<ChainDifference> differences;
};

namespace FirewallReportJson {

std::optional<FirewallReport> parse(const QByteArray &json);

}
