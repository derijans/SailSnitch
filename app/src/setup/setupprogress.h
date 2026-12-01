#pragma once

#include <QObject>
#include <QString>

class SetupProgress : public QObject
{
    Q_OBJECT
    Q_PROPERTY(bool completed READ completed NOTIFY completedChanged)

public:
    explicit SetupProgress(QString filePath, QObject *parent = nullptr);

    static QString standardFilePath();

    [[nodiscard]] bool completed() const;
    Q_INVOKABLE void markCompleted();

signals:
    void completedChanged();

private:
    QString m_filePath;
    bool m_completed;
};
