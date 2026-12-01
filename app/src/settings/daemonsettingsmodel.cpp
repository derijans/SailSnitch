#include "daemonsettingsmodel.h"

DaemonSettingsModel::DaemonSettingsModel(QObject *parent)
    : QObject(parent)
{
}

bool DaemonSettingsModel::connected() const
{
    return m_state.connected;
}

bool DaemonSettingsModel::known() const
{
    return m_state.known;
}

QString DaemonSettingsModel::defaultAction() const
{
    return m_state.defaultAction;
}

QString DaemonSettingsModel::logLevel() const
{
    return m_state.logLevel;
}

bool DaemonSettingsModel::intercepting() const
{
    return m_state.intercepting;
}

void DaemonSettingsModel::setDefaultAction(const QString &action)
{
    if (changeable() && action != m_state.defaultAction) {
        emit defaultActionChangeRequested(action);
    }
}

void DaemonSettingsModel::setLogLevel(const QString &level)
{
    if (changeable() && level != m_state.logLevel) {
        emit logLevelChangeRequested(level);
    }
}

void DaemonSettingsModel::setIntercepting(bool intercepting)
{
    if (changeable() && intercepting != m_state.intercepting) {
        emit interceptionChangeRequested(intercepting);
    }
}

void DaemonSettingsModel::apply(const AgentSettings &settings)
{
    if (settings.daemon == m_state) {
        return;
    }
    m_state = settings.daemon;
    emit changed();
}

bool DaemonSettingsModel::changeable() const
{
    return m_state.connected && m_state.known;
}
