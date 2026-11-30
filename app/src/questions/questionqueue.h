#pragma once

#include "connections/connection.h"

#include <QObject>
#include <QVariantMap>
#include <QVector>

#include <optional>

class AppIcons;
class AppNames;

struct OpenQuestion {
    QString token;
    QString appName;
    QuestionDetails details;
};

class QuestionQueue : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool hasQuestion READ hasQuestion NOTIFY currentChanged)
    Q_PROPERTY(QVariantMap current READ current NOTIFY currentChanged)
    Q_PROPERTY(int waitingCount READ waitingCount NOTIFY currentChanged)

public:
    QuestionQueue(AppNames &appNames, AppIcons &appIcons, QObject *parent = nullptr);

    [[nodiscard]] bool hasQuestion() const;
    [[nodiscard]] QVariantMap current() const;
    [[nodiscard]] int waitingCount() const;
    [[nodiscard]] std::optional<OpenQuestion> currentQuestion() const;

    void add(const QString &token, const QuestionDetails &details);
    void remove(const QString &token);

signals:
    void currentChanged();
    void presentRequested();

private:
    struct Entry {
        OpenQuestion question;
        QVariantMap shown;
    };

    [[nodiscard]] QVariantMap shownFields(const OpenQuestion &question) const;
    [[nodiscard]] int indexOf(const QString &token) const;
    void removeAtDeadline(const QString &token, const QDateTime &deadline);

    AppNames *m_appNames;
    AppIcons *m_appIcons;
    QVector<Entry> m_entries;
};
