#pragma once

#include <QCoreApplication>
#include <QHash>
#include <QVariantList>
#include <QVariantMap>

#include <array>

namespace TermList {

struct Term {
    const char *key;
    const char *text;
};

inline QString translated(const char *context, const Term &term)
{
    return QCoreApplication::translate(context, term.text);
}

template <std::size_t TermCount>
QVariantList choices(const char *context, const std::array<Term, TermCount> &terms)
{
    QVariantList list;
    for (const Term &term : terms) {
        list.append(QVariantMap{
            {QStringLiteral("key"), QLatin1String(term.key)},
            {QStringLiteral("text"), translated(context, term)},
        });
    }
    return list;
}

template <std::size_t TermCount>
QHash<QString, QString> textsByKey(const char *context, const std::array<Term, TermCount> &terms)
{
    QHash<QString, QString> texts;
    for (const Term &term : terms) {
        texts.insert(QLatin1String(term.key), translated(context, term));
    }
    return texts;
}

}
