#include "ruleterms.h"

#include "rules/rulematch.h"

#include <QCoreApplication>
#include <QVariantMap>

#include <array>

namespace {

struct Term {
    const char *key;
    const char *text;
};

constexpr Term allowTerm{"allow", QT_TRANSLATE_NOOP("RuleTerms", "Allow")};
constexpr Term denyTerm{"deny", QT_TRANSLATE_NOOP("RuleTerms", "Deny")};
constexpr Term rejectTerm{"reject", QT_TRANSLATE_NOOP("RuleTerms", "Reject")};

constexpr Term alwaysTerm{"always", QT_TRANSLATE_NOOP("RuleTerms", "Always")};
constexpr Term untilRestartTerm{"until restart", QT_TRANSLATE_NOOP("RuleTerms", "Until restart")};
constexpr Term onceTerm{"once", QT_TRANSLATE_NOOP("RuleTerms", "Once")};
constexpr std::array timedTerms{
    Term{"30s", QT_TRANSLATE_NOOP("RuleTerms", "30 seconds")},
    Term{"5m", QT_TRANSLATE_NOOP("RuleTerms", "5 minutes")},
    Term{"15m", QT_TRANSLATE_NOOP("RuleTerms", "15 minutes")},
    Term{"30m", QT_TRANSLATE_NOOP("RuleTerms", "30 minutes")},
    Term{"1h", QT_TRANSLATE_NOOP("RuleTerms", "1 hour")},
    Term{"12h", QT_TRANSLATE_NOOP("RuleTerms", "12 hours")},
    Term{"24h", QT_TRANSLATE_NOOP("RuleTerms", "24 hours")},
};

constexpr std::array ruleActionTerms{allowTerm, denyTerm, rejectTerm};

template <std::size_t FirstCount, std::size_t MiddleCount, std::size_t LastCount>
constexpr std::array<Term, FirstCount + MiddleCount + LastCount> joined(const std::array<Term, FirstCount> &first,
                                                                        const std::array<Term, MiddleCount> &middle,
                                                                        const std::array<Term, LastCount> &last)
{
    std::array<Term, FirstCount + MiddleCount + LastCount> terms{};
    std::size_t next = 0;
    for (const Term &term : first) {
        terms.at(next++) = term;
    }
    for (const Term &term : middle) {
        terms.at(next++) = term;
    }
    for (const Term &term : last) {
        terms.at(next++) = term;
    }
    return terms;
}

constexpr auto answerDurationTerms = joined(std::array{onceTerm}, timedTerms, std::array{untilRestartTerm, alwaysTerm});
constexpr auto ruleDurationTerms = joined(std::array<Term, 0>{}, timedTerms, std::array{untilRestartTerm, alwaysTerm});

QString translated(const Term &term)
{
    return QCoreApplication::translate("RuleTerms", term.text);
}

QVariantList protocolChoices()
{
    QVariantList list{QVariantMap{
        {QStringLiteral("key"), QString()},
        {QStringLiteral("text"), QCoreApplication::translate("RuleTerms", QT_TRANSLATE_NOOP("RuleTerms", "Any"))},
    }};
    for (const QString &protocol : RuleMatchProtocols::known) {
        list.append(QVariantMap{{QStringLiteral("key"), protocol}, {QStringLiteral("text"), protocol.toUpper()}});
    }
    return list;
}

template <std::size_t TermCount>
QVariantList choices(const std::array<Term, TermCount> &terms)
{
    QVariantList list;
    for (const Term &term : terms) {
        list.append(QVariantMap{
            {QStringLiteral("key"), QLatin1String(term.key)},
            {QStringLiteral("text"), translated(term)},
        });
    }
    return list;
}

template <std::size_t TermCount>
QHash<QString, QString> textsByKey(const std::array<Term, TermCount> &terms)
{
    QHash<QString, QString> texts;
    for (const Term &term : terms) {
        texts.insert(QLatin1String(term.key), translated(term));
    }
    return texts;
}

}

RuleTerms::RuleTerms(QObject *parent)
    : QObject(parent)
    , m_answerDurations(choices(answerDurationTerms))
    , m_ruleActions(choices(ruleActionTerms))
    , m_ruleDurations(choices(ruleDurationTerms))
    , m_protocols(protocolChoices())
    , m_actionTexts(textsByKey(ruleActionTerms))
    , m_durationTexts(textsByKey(answerDurationTerms))
{
}


QVariantList RuleTerms::answerDurations() const
{
    return m_answerDurations;
}


QVariantList RuleTerms::ruleActions() const
{
    return m_ruleActions;
}

QVariantList RuleTerms::ruleDurations() const
{
    return m_ruleDurations;
}

QString RuleTerms::actionText(const QString &action) const
{
    return m_actionTexts.value(action, action);
}

QString RuleTerms::durationText(const QString &duration) const
{
    return m_durationTexts.value(duration, duration);
}

QVariantList RuleTerms::protocols() const
{
    return m_protocols;
}
