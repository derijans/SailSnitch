#pragma once

#include "firewallreport.h"

#include <QString>

namespace ChainDifferenceText {

QString location(const ChainDifference &difference);
QString describe(const ChainDifference &difference);

}
