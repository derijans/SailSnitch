#include "rulematchcheck.h"

#include <QCoreApplication>
#include <QHostAddress>
#include <QRegularExpression>

#include <limits>

namespace {

constexpr int maxHostNameLength = 253;
constexpr quint16 lowestPort = 1;

QString translated(const char *text)
{
    return QCoreApplication::translate("RuleMatchCheck", text);
}

bool isHostName(const QString &host)
{
    static const QRegularExpression hostName(QStringLiteral(R"(^[A-Za-z0-9_]([A-Za-z0-9_-]*\.?)*$)"));
    return host.size() <= maxHostNameLength && !host.contains(QStringLiteral("..")) && hostName.match(host).hasMatch();
}

bool isAddressOrNetwork(const QString &address)
{
    if (address.contains(QLatin1Char('/'))) {
        return !QHostAddress::parseSubnet(address).first.isNull();
    }
    return !QHostAddress(address).isNull();
}

bool isPort(const QString &port)
{
    bool isNumber = false;
    const uint value = port.toUInt(&isNumber);
    return isNumber && value >= lowestPort && value <= std::numeric_limits<quint16>::max();
}

}

QString RuleMatchCheck::problemWith(const RuleMatch &match)
{
    if (match.matchesEverything()) {
        return translated(QT_TRANSLATE_NOOP("RuleMatchCheck", "Choose an app or at least one destination detail."));
    }
    if (!match.host.isEmpty() && !isHostName(match.host)) {
        return translated(QT_TRANSLATE_NOOP("RuleMatchCheck", "The host name is not valid."));
    }
    if (!match.address.isEmpty() && !isAddressOrNetwork(match.address)) {
        return translated(QT_TRANSLATE_NOOP("RuleMatchCheck", "Enter an IP address or a network such as 192.0.2.0/24."));
    }
    if (!match.port.isEmpty() && !isPort(match.port)) {
        return translated(QT_TRANSLATE_NOOP("RuleMatchCheck", "The port must be a number from 1 to 65535."));
    }
    if (!match.protocol.isEmpty() && !RuleMatchProtocols::known.contains(match.protocol)) {
        return translated(QT_TRANSLATE_NOOP("RuleMatchCheck", "The protocol is not supported."));
    }
    return {};
}
