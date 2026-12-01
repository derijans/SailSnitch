#include "settingterms.h"

#include "termlist.h"

namespace {

using TermList::Term;

constexpr const char *termContext = "SettingTerms";

constexpr std::array defaultTargetTerms{
    Term{"app", QT_TRANSLATE_NOOP("SettingTerms", "This app")},
    Term{"command", QT_TRANSLATE_NOOP("SettingTerms", "Command line (unverified)")},
    Term{"dest.host", QT_TRANSLATE_NOOP("SettingTerms", "Every app to the host")},
    Term{"dest.ip", QT_TRANSLATE_NOOP("SettingTerms", "Every app to the IP")},
    Term{"dest.port", QT_TRANSLATE_NOOP("SettingTerms", "Every app to the port")},
    Term{"user.id", QT_TRANSLATE_NOOP("SettingTerms", "Every app of the user")},
};

constexpr std::array defaultFieldTerms{
    Term{"dest.host", QT_TRANSLATE_NOOP("SettingTerms", "Host")},
    Term{"dest.ip", QT_TRANSLATE_NOOP("SettingTerms", "Destination IP")},
    Term{"dest.port", QT_TRANSLATE_NOOP("SettingTerms", "Destination port")},
    Term{"user.id", QT_TRANSLATE_NOOP("SettingTerms", "User id")},
    Term{"process.hash.md5", QT_TRANSLATE_NOOP("SettingTerms", "Program checksum")},
};

constexpr std::array logLevelTerms{
    Term{"debug", QT_TRANSLATE_NOOP("SettingTerms", "Debug")},
    Term{"info", QT_TRANSLATE_NOOP("SettingTerms", "Info")},
    Term{"important", QT_TRANSLATE_NOOP("SettingTerms", "Important")},
    Term{"warning", QT_TRANSLATE_NOOP("SettingTerms", "Warning")},
    Term{"error", QT_TRANSLATE_NOOP("SettingTerms", "Error")},
};

}

SettingTerms::SettingTerms(QObject *parent)
    : QObject(parent)
    , m_defaultTargets(TermList::choices(termContext, defaultTargetTerms))
    , m_defaultFields(TermList::choices(termContext, defaultFieldTerms))
    , m_logLevels(TermList::choices(termContext, logLevelTerms))
{
}

QVariantList SettingTerms::defaultTargets() const
{
    return m_defaultTargets;
}

QVariantList SettingTerms::defaultFields() const
{
    return m_defaultFields;
}

QVariantList SettingTerms::logLevels() const
{
    return m_logLevels;
}
