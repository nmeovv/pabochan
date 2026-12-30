cmake_minimum_required(VERSION 3.25)
project(pabochan_cpp CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

set(USERVER_DIR /opt/userver CACHE PATH "userver sources")
set(USERVER_FEATURE_POSTGRESQL ON CACHE BOOL "" FORCE)
add_subdirectory(${USERVER_DIR} ${CMAKE_BINARY_DIR}/userver EXCLUDE_FROM_ALL)

option(PABOCHAN_APP "Build the service, not only userver" ON)
if(PABOCHAN_APP AND EXISTS ${CMAKE_SOURCE_DIR}/src/CMakeLists.txt)
    add_subdirectory(src)
endif()
