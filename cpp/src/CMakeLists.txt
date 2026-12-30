userver_setup_environment()
find_package(libdeflate REQUIRED)

set(PABOCHAN_STATIC_DIR /src/internal/web/static CACHE PATH "Static files of the Go version, embedded into the binary")
include(assets/embed.cmake)
pabochan_embed_static(${PABOCHAN_STATIC_DIR} ${CMAKE_CURRENT_BINARY_DIR}/embedded_files.cpp)

# Plain C++ without userver, so it also builds alone.
file(GLOB PABOCHAN_PLAIN CONFIGURE_DEPENDS i18n/*.cpp markup/*.cpp view/*.cpp)

add_executable(pabochan
    ${PABOCHAN_PLAIN}
    main.cpp
    assets/assets.cpp
    config/site.cpp
    forms/captcha_store.cpp
    forms/form_tokens.cpp
    handlers/boards.cpp
    handlers/favicon.cpp
    handlers/health.cpp
    handlers/home.cpp
    handlers/not_found.cpp
    handlers/releases.cpp
    handlers/robots.cpp
    handlers/static_files.cpp
    handlers/threads.cpp
    store/boards.cpp
    store/posts.cpp
    store/releases.cpp
    store/settings.cpp
    store/site_store.cpp
    store/threads.cpp
    web/common_headers.cpp
    web/gzip.cpp
    web/gzip_middleware.cpp
    web/handler.cpp
    web/page_cache.cpp
    web/page_context.cpp
    web/page_handler.cpp
    web/ranges.cpp
    web/responses.cpp
    web/visitor.cpp
    web/whole_page.cpp
    ${CMAKE_CURRENT_BINARY_DIR}/embedded_files.cpp
)
target_include_directories(pabochan PRIVATE ${CMAKE_CURRENT_SOURCE_DIR})
target_compile_options(pabochan PRIVATE -Wall -Wextra -Wpedantic)
target_link_libraries(pabochan PRIVATE userver::core userver::postgresql libdeflate::libdeflate_static)
