#pragma once

#include "connection.h"

#include <QVariantMap>
#include <QVector>

#include <optional>

class QByteArray;

namespace ConnectionJson {

std::optional<Connection> parseConnection(const QByteArray &json);
std::optional<QVector<ConnectionEvent>> parseEvents(const QByteArray &json);
QVariantMap toVariantMap(const Connection &connection);

}
