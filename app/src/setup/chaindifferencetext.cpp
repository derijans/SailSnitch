#include "chaindifferencetext.h"

#include <QCoreApplication>
#include <QStringList>

namespace {

constexpr const char *context = "ChainDifferenceText";

QString translated(const char *text)
{
    return QCoreApplication::translate(context, text);
}

QString familyLabel(const QString &family)
{
    if (family == QLatin1String("ipv6")) {
        return QStringLiteral("IPv6");
    }
    return QStringLiteral("IPv4");
}

QString chainLabel(const ChainDifference &difference)
{
    if (difference.nameHidden) {
        return translated(QT_TRANSLATE_NOOP("ChainDifferenceText", "(name hidden)"));
    }
    return difference.chain;
}

QStringList changesOfBothSides(const ChainCount &saved, const ChainCount &live)
{
    QStringList changes;
    if (saved.policy != live.policy) {
        changes << translated(QT_TRANSLATE_NOOP("ChainDifferenceText", "policy %1 in the backup, %2 now"))
                       .arg(saved.policy, live.policy);
    }
    if (saved.rules != live.rules) {
        changes << translated(QT_TRANSLATE_NOOP("ChainDifferenceText", "%1 rules in the backup, %2 now"))
                       .arg(saved.rules)
                       .arg(live.rules);
    }
    return changes;
}

}

QString ChainDifferenceText::location(const ChainDifference &difference)
{
    return QStringList{familyLabel(difference.family), difference.table, chainLabel(difference)}.join(QLatin1Char(' '));
}

QString ChainDifferenceText::describe(const ChainDifference &difference)
{
    if (!difference.live && difference.saved) {
        return translated(QT_TRANSLATE_NOOP("ChainDifferenceText", "missing now, %1 rules in the backup"))
            .arg(difference.saved->rules);
    }
    if (!difference.saved && difference.live) {
        return translated(QT_TRANSLATE_NOOP("ChainDifferenceText", "not in the backup, %1 rules now"))
            .arg(difference.live->rules);
    }
    if (difference.saved && difference.live) {
        return changesOfBothSides(*difference.saved, *difference.live).join(QStringLiteral("; "));
    }
    return {};
}
