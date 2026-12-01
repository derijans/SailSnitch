#include "promptsettings.h"

#include "settingsjson.h"

PromptSettings::PromptSettings(QObject *parent)
    : QObject(parent)
{
}

bool PromptSettings::loaded() const
{
    return m_loaded;
}

QString PromptSettings::action() const
{
    return m_settings.prompt.action;
}

QString PromptSettings::duration() const
{
    return m_settings.prompt.duration;
}

QString PromptSettings::target() const
{
    return m_settings.prompt.target;
}

QStringList PromptSettings::alsoMatch() const
{
    return m_settings.prompt.alsoMatch;
}

int PromptSettings::timeoutSeconds() const
{
    return m_settings.promptTimeoutSeconds;
}

int PromptSettings::quietPeriodSeconds() const
{
    return m_settings.quietPeriodSeconds;
}

int PromptSettings::timeoutMinSeconds() const
{
    return m_settings.limits.promptTimeoutMinSeconds;
}

int PromptSettings::timeoutMaxSeconds() const
{
    return m_settings.limits.promptTimeoutMaxSeconds;
}

int PromptSettings::quietPeriodMaxSeconds() const
{
    return m_settings.limits.quietPeriodMaxSeconds;
}

void PromptSettings::setAction(const QString &action)
{
    PromptDefaults defaults = m_settings.prompt;
    defaults.action = action;
    requestDefaults(defaults);
}

void PromptSettings::setDuration(const QString &duration)
{
    PromptDefaults defaults = m_settings.prompt;
    defaults.duration = duration;
    requestDefaults(defaults);
}

void PromptSettings::setTarget(const QString &target)
{
    PromptDefaults defaults = m_settings.prompt;
    defaults.target = target;
    defaults.alsoMatch.removeAll(target);
    requestDefaults(defaults);
}

void PromptSettings::setFieldChecked(const QString &field, bool checked)
{
    if (field == m_settings.prompt.target) {
        return;
    }
    PromptDefaults defaults = m_settings.prompt;
    defaults.alsoMatch.removeAll(field);
    if (checked) {
        defaults.alsoMatch.append(field);
    }
    requestDefaults(defaults);
}

void PromptSettings::setTimeoutSeconds(int seconds)
{
    if (seconds != m_settings.promptTimeoutSeconds && seconds > 0) {
        emit timeoutChangeRequested(static_cast<uint>(seconds));
    }
}

void PromptSettings::setQuietPeriodSeconds(int seconds)
{
    if (seconds != m_settings.quietPeriodSeconds && seconds >= 0) {
        emit quietPeriodChangeRequested(static_cast<uint>(seconds));
    }
}

void PromptSettings::apply(const AgentSettings &settings)
{
    m_loaded = true;
    m_settings = settings;
    emit changed();
    emit defaultsLoaded(settings.prompt);
}

void PromptSettings::requestDefaults(const PromptDefaults &defaults)
{
    if (m_loaded && !(defaults == m_settings.prompt)) {
        emit defaultsChangeRequested(QString::fromUtf8(SettingsJson::writePromptDefaults(defaults)));
    }
}
