cmake_minimum_required(VERSION 3.19)
project(sailsnitch VERSION 0.1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
set(CMAKE_AUTOMOC ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

find_package(Qt5 5.6 REQUIRED COMPONENTS Core DBus Gui Network Qml Quick)
find_package(PkgConfig REQUIRED)
pkg_search_module(SAILFISHAPP REQUIRED IMPORTED_TARGET sailfishapp)

include(CTest)

add_subdirectory(src)
if(BUILD_TESTING)
    add_subdirectory(tests)
endif()

include(GNUInstallDirs)

install(DIRECTORY qml
    DESTINATION ${CMAKE_INSTALL_DATADIR}/${PROJECT_NAME}
)
install(FILES ${PROJECT_NAME}.desktop
    DESTINATION ${CMAKE_INSTALL_DATADIR}/applications
)
install(FILES sailjail/SailSnitch.permission
    DESTINATION ${CMAKE_INSTALL_FULL_SYSCONFDIR}/sailjail/permissions
)
foreach(icon_size 86x86 108x108 128x128 172x172)
    install(FILES icons/${icon_size}/${PROJECT_NAME}.png
        DESTINATION ${CMAKE_INSTALL_DATADIR}/icons/hicolor/${icon_size}/apps
    )
endforeach()
