add_library(sailsnitch-backend STATIC
    agent/agentbusaddress.h
    agent/agentclient.cpp
    agent/agentclient.h
    agent/agenterrors.cpp
    agent/agenterrors.h
    apps/appnames.cpp
    apps/appnames.h
    apps/desktopentry.cpp
    apps/desktopentry.h
    connections/connection.h
    connections/connectionjson.cpp
    connections/connectionjson.h
    connections/connectionlogmodel.cpp
    connections/connectionlogmodel.h
    rules/rule.h
    rules/rulefiltermodel.cpp
    rules/rulefiltermodel.h
    rules/rulejson.cpp
    rules/rulejson.h
    rules/rulelistmodel.cpp
    rules/rulelistmodel.h
    service/appservice.cpp
    service/appservice.h
    backend.cpp
    backend.h
)
target_include_directories(sailsnitch-backend PUBLIC ${CMAKE_CURRENT_SOURCE_DIR})
target_link_libraries(sailsnitch-backend PUBLIC Qt5::Core Qt5::DBus)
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
