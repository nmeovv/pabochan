#pragma once

#include <chrono>

#include "web/page_handler.hpp"

namespace pabochan {

// Release days are Korean dates.
std::chrono::sys_days KoreanToday();

// GET /releases/?year=&month=&artist=
class Releases final : public PageHandler {
public:
    static constexpr std::string_view kName = "handler-releases";

    using PageHandler::PageHandler;

private:
    std::string Render(const PageRequest& request) const override;
};

// GET /releases adds the slash.
class ReleasesSlash final : public PageHandler {
public:
    static constexpr std::string_view kName = "handler-releases-slash";

    using PageHandler::PageHandler;

private:
    std::string Render(const PageRequest& request) const override;
};

}  // namespace pabochan
