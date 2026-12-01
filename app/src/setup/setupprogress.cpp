#include "setupprogress.h"

#include <QSettings>
#include <QStandardPaths>

#include <utility>

namespace {

constexpr const char *completedKey = "setup/completed";
constexpr const char *sandboxConfigFile = "/org.sailsnitch/App/setup.ini";

bool readCompleted(const QString &filePath)
{
    return QSettings(filePath, QSettings::IniFormat).value(QLatin1String(completedKey), false).toBool();
}

}

SetupProgress::SetupProgress(QString filePath, QObject *parent)
    : QObject(parent)
    , m_filePath(std::move(filePath))
    , m_completed(readCompleted(m_filePath))
{
}

QString SetupProgress::standardFilePath()
{
    return QStandardPaths::writableLocation(QStandardPaths::GenericConfigLocation) + QLatin1String(sandboxConfigFile);
}

bool SetupProgress::completed() const
{
    return m_completed;
}

void SetupProgress::markCompleted()
{
    if (m_completed) {
        return;
    }
    QSettings file(m_filePath, QSettings::IniFormat);
    file.setValue(QLatin1String(completedKey), true);
    file.sync();
    if (file.status() != QSettings::NoError) {
        qWarning("Cannot save the setup progress");
    }
    m_completed = true;
    emit completedChanged();
}
