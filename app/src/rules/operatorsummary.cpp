#include "operatorsummary.h"

#include <QCoreApplication>
#include <QJsonArray>
#include <QStringList>
#include <QVector>

namespace {

const QString listType = QStringLiteral("list");
const QString indentStep = QStringLiteral("    ");

struct PendingLine {
    QJsonObject ruleOperator;
    QString indent;
};

QString translated(const char *text)
{
    return QCoreApplication::translate("OperatorSummary", text);
}

QString comparisonOf(const QString &type)
{
    if (type == QLatin1String("simple")) {
        return translated(QT_TRANSLATE_NOOP("OperatorSummary", "is"));
    }
    if (type == QLatin1String("regexp")) {
        return translated(QT_TRANSLATE_NOOP("OperatorSummary", "matches"));
    }
    if (type == QLatin1String("network")) {
        return translated(QT_TRANSLATE_NOOP("OperatorSummary", "is in"));
    }
    if (type == QLatin1String("lists")) {
        return translated(QT_TRANSLATE_NOOP("OperatorSummary", "is listed in"));
    }
    return type;
}

QString conditionLine(const QJsonObject &ruleOperator)
{
    return QStringList{ruleOperator.value(QLatin1String("operand")).toString(),
                       comparisonOf(ruleOperator.value(QLatin1String("type")).toString()),
                       ruleOperator.value(QLatin1String("data")).toString()}
        .join(QLatin1Char(' '));
}

void pushChildrenInOrder(const QJsonArray &children, const QString &indent, QVector<PendingLine> &stack)
{
    for (auto child = children.end(); child != children.begin();) {
        --child;
        stack.append({(*child).toObject(), indent});
    }
}

}

QString OperatorSummary::describe(const QJsonObject &ruleOperator)
{
    QStringList lines;
    QVector<PendingLine> stack{{ruleOperator, QString()}};
    while (!stack.isEmpty()) {
        const PendingLine next = stack.takeLast();
        if (next.ruleOperator.value(QLatin1String("type")).toString() != listType) {
            lines.append(next.indent + conditionLine(next.ruleOperator));
            continue;
        }
        lines.append(next.indent + translated(QT_TRANSLATE_NOOP("OperatorSummary", "all of:")));
        pushChildrenInOrder(next.ruleOperator.value(listType).toArray(), next.indent + indentStep, stack);
    }
    return lines.join(QLatin1Char('\n'));
}
