#include "questionqueue.h"

#include "apps/appicons.h"
#include "apps/appnames.h"
#include "connections/connectionjson.h"

#include <QTimer>

#include <algorithm>
#include <limits>

QuestionQueue::QuestionQueue(AppNames &appNames, AppIcons &appIcons, QObject *parent)
    : QObject(parent)
    , m_appNames(&appNames)
    , m_appIcons(&appIcons)
{
}

bool QuestionQueue::hasQuestion() const
{
    return !m_entries.isEmpty();
}

QVariantMap QuestionQueue::current() const
{
    return hasQuestion() ? m_entries.first().shown : QVariantMap();
}

int QuestionQueue::waitingCount() const
{
    return std::max(0, m_entries.size() - 1);
}

std::optional<OpenQuestion> QuestionQueue::currentQuestion() const
{
    if (!hasQuestion()) {
        return std::nullopt;
    }
    return m_entries.first().question;
}

void QuestionQueue::add(const QString &token, const QuestionDetails &details)
{
    const OpenQuestion question{token, m_appNames->displayName(details.connection.appIdentity), details};
    const Entry entry{question, shownFields(question)};
    const int existing = indexOf(token);
    if (existing < 0) {
        m_entries.append(entry);
    } else {
        m_entries[existing] = entry;
    }
    emit currentChanged();
    removeAtDeadline(token, details.deadline);
    emit presentRequested();
}

void QuestionQueue::remove(const QString &token)
{
    const int existing = indexOf(token);
    if (existing < 0) {
        return;
    }
    m_entries.remove(existing);
    emit currentChanged();
}

QVariantMap QuestionQueue::shownFields(const OpenQuestion &question) const
{
    QVariantMap shown = ConnectionJson::toVariantMap(question.details.connection);
    shown.insert(QStringLiteral("token"), question.token);
    shown.insert(QStringLiteral("deadline"), question.details.deadline);
    shown.insert(QStringLiteral("appName"), question.appName);
    shown.insert(QStringLiteral("appIcon"), m_appIcons->iconSource(question.details.connection.appIdentity));
    return shown;
}

int QuestionQueue::indexOf(const QString &token) const
{
    const auto *const found = std::find_if(m_entries.cbegin(), m_entries.cend(),
                                           [&token](const Entry &entry) { return entry.question.token == token; });
    return found == m_entries.cend() ? -1 : static_cast<int>(std::distance(m_entries.cbegin(), found));
}

void QuestionQueue::removeAtDeadline(const QString &token, const QDateTime &deadline)
{
    if (!deadline.isValid()) {
        return;
    }
    const qint64 delay = std::max<qint64>(0, QDateTime::currentDateTime().msecsTo(deadline));
    QTimer::singleShot(static_cast<int>(std::min<qint64>(delay, std::numeric_limits<int>::max())), this,
                       [this, token] { remove(token); });
}
