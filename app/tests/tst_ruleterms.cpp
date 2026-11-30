#include "terms/ruleterms.h"

#include <QtTest>

class RuleTermsTest : public QObject
{
    Q_OBJECT

private slots:
    void offersOpenSnitchDurationsForAnswers();
    void offersSavedDurationsForRules();
    void offersAllDaemonActionsForRules();
    void describesKnownTerms();
    void showsUnknownTermsAsTheyAre();
    void offersAnyAndTheDaemonProtocols();
};

namespace {

QStringList timedPresets()
{
    return {QStringLiteral("30s"), QStringLiteral("5m"),  QStringLiteral("15m"), QStringLiteral("30m"),
            QStringLiteral("1h"),  QStringLiteral("12h"), QStringLiteral("24h")};
}

QStringList keysOf(const QVariantList &choices)
{
    QStringList keys;
    for (const QVariant &choice : choices) {
        keys.append(choice.toMap().value(QStringLiteral("key")).toString());
    }
    return keys;
}

}

void RuleTermsTest::offersOpenSnitchDurationsForAnswers()
{
    const RuleTerms terms;

    const QStringList expected = QStringList{QStringLiteral("once")} + timedPresets() +
                                 QStringList{QStringLiteral("until restart"), QStringLiteral("always")};

    QCOMPARE(keysOf(terms.answerDurations()), expected);
}

void RuleTermsTest::offersSavedDurationsForRules()
{
    const RuleTerms terms;

    QCOMPARE(keysOf(terms.ruleDurations()),
             (timedPresets() + QStringList{QStringLiteral("until restart"), QStringLiteral("always")}));
}

void RuleTermsTest::offersAllDaemonActionsForRules()
{
    const RuleTerms terms;

    QCOMPARE(keysOf(terms.ruleActions()),
             (QStringList{QStringLiteral("allow"), QStringLiteral("deny"), QStringLiteral("reject")}));
}

void RuleTermsTest::describesKnownTerms()
{
    const RuleTerms terms;

    QCOMPARE(terms.actionText(QStringLiteral("reject")), QStringLiteral("Reject"));
    QCOMPARE(terms.durationText(QStringLiteral("until restart")), QStringLiteral("Until restart"));
    QCOMPARE(terms.durationText(QStringLiteral("12h")), QStringLiteral("12 hours"));
}

void RuleTermsTest::showsUnknownTermsAsTheyAre()
{
    const RuleTerms terms;

    QCOMPARE(terms.durationText(QStringLiteral("45m")), QStringLiteral("45m"));
    QCOMPARE(terms.actionText(QStringLiteral("drop")), QStringLiteral("drop"));
}

void RuleTermsTest::offersAnyAndTheDaemonProtocols()
{
    const RuleTerms terms;

    QCOMPARE(keysOf(terms.protocols()), (QStringList{QString(), QStringLiteral("tcp"), QStringLiteral("udp"),
                                                     QStringLiteral("tcp6"), QStringLiteral("udp6")}));
    QCOMPARE(terms.protocols().first().toMap().value(QStringLiteral("text")).toString(), QStringLiteral("Any"));
}

QTEST_GUILESS_MAIN(RuleTermsTest)
#include "tst_ruleterms.moc"
