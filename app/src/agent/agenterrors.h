#pragma once

#include <QString>

class QDBusError;

namespace AgentErrors {

QString describe(const QDBusError &error);

}
