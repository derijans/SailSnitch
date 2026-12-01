#pragma once

#include "agentsettings.h"

#include <QByteArray>

#include <optional>

namespace SettingsJson {

std::optional<AgentSettings> parse(const QByteArray &json);
QByteArray writePromptDefaults(const PromptDefaults &defaults);

}
