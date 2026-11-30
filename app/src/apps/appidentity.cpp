#include "appidentity.h"

std::optional<QString> AppIdentity::desktopId(const QString &identity)
{
    if (!identity.startsWith(appPrefix)) {
        return std::nullopt;
    }
    return identity.mid(appPrefix.size());
}
