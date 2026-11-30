#pragma once

#include <QString>

struct Rule {
    QString name;
    QString description;
    QString action;
    QString duration;
    bool enabled = false;
    QString appIdentity;
    QString destination;
};
