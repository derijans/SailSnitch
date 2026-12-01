add_library(sailsnitch-backend STATIC
    agent/agentbusaddress.h
    agent/agentclient.cpp
    agent/agentclient.h
    agent/agentcall.cpp
    agent/agentcall.h
    agent/agenterrors.cpp
    agent/agenterrors.h
    agent/firewallbackupclient.cpp
    agent/firewallbackupclient.h
    agent/settingsclient.cpp
    agent/settingsclient.h
    apps/appicons.cpp
    apps/appicons.h
    apps/appidentity.cpp
    apps/appidentity.h
    apps/applicationsdirectory.cpp
    apps/applicationsdirectory.h
    apps/appnames.cpp
    apps/appnames.h
    apps/desktopentry.cpp
    apps/desktopentry.h
    apps/filenames.cpp
    apps/filenames.h
    connections/connection.h
    connections/connectionjson.cpp
    connections/connectionjson.h
    connections/connectionlogmodel.cpp
    connections/connectionlogmodel.h
    connections/eventhistory.cpp
    connections/eventhistory.h
    questions/answerjsonwriter.cpp
    questions/answerjsonwriter.h
    questions/promptchoices.cpp
    questions/promptchoices.h
    questions/promptfields.cpp
    questions/promptfields.h
    questions/prompttargets.cpp
    questions/prompttargets.h
    questions/questionqueue.cpp
    questions/questionqueue.h
    rules/rule.h
    rules/operatorsummary.cpp
    rules/operatorsummary.h
    rules/ruleappstate.cpp
    rules/ruleappstate.h
    rules/ruleduration.cpp
    rules/ruleduration.h
    rules/ruleeditor.cpp
    rules/ruleeditor.h
    rules/rulefiltermodel.cpp
    rules/rulefiltermodel.h
    rules/rulejson.cpp
    rules/rulejson.h
    rules/rulelistmodel.cpp
    rules/rulelistmodel.h
    rules/rulematch.cpp
    rules/rulematch.h
    rules/rulematchcheck.cpp
    rules/rulematchcheck.h
    service/appservice.cpp
    service/appservice.h
    settings/agentsettings.h
    settings/daemonsettingsmodel.cpp
    settings/daemonsettingsmodel.h
    settings/promptsettings.cpp
    settings/promptsettings.h
    settings/settingsjson.cpp
    settings/settingsjson.h
    setup/chaindifferencemodel.cpp
    setup/chaindifferencemodel.h
    setup/chaindifferencetext.cpp
    setup/chaindifferencetext.h
    setup/firewallbackupstatus.cpp
    setup/firewallbackupstatus.h
    setup/firewallreport.cpp
    setup/firewallreport.h
    setup/setupprogress.cpp
    setup/setupprogress.h
    terms/ruleterms.cpp
    terms/ruleterms.h
    terms/settingterms.cpp
    terms/settingterms.h
    terms/termlist.h
    backend.cpp
    backend.h
)
target_include_directories(sailsnitch-backend PUBLIC ${CMAKE_CURRENT_SOURCE_DIR})
target_link_libraries(sailsnitch-backend PUBLIC Qt5::Core Qt5::DBus Qt5::Network)
target_compile_definitions(sailsnitch-backend PUBLIC
    QT_NO_CAST_FROM_ASCII
    QT_NO_CAST_TO_ASCII
    QT_NO_URL_CAST_FROM_STRING
)
target_compile_options(sailsnitch-backend PUBLIC -Wall -Wextra -Wpedantic)

add_executable(sailsnitch main.cpp)
target_link_libraries(sailsnitch PRIVATE
    sailsnitch-backend
    Qt5::Gui
    Qt5::Qml
    Qt5::Quick
    PkgConfig::SAILFISHAPP
)
target_compile_definitions(sailsnitch PRIVATE
    $<$<OR:$<CONFIG:Debug>,$<CONFIG:RelWithDebInfo>>:QT_QML_DEBUG>
)

install(TARGETS sailsnitch RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
