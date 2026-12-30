#pragma once

#include "web/page_handler.hpp"

namespace pabochan {

// GET /
class Home final : public PageHandler {
public:
    static constexpr std::string_view kName = "handler-home";

    using PageHandler::PageHandler;

private:
    std::string Render(const PageRequest& request) const override;
};

}  // namespace pabochan
