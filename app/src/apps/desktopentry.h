#pragma once

#include <QString>

#include <optional>

class QIODevice;

namespace DesktopEntry {

std::optional<QString> readName(QIODevice &desktopFile);

}
