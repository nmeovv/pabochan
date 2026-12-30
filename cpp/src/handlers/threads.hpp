#pragma once

#include "web/page_handler.hpp"

namespace pabochan {

// GET /{board}/{thread}?page=&reply=
class ThreadPage final : public PageHandler {
public:
    static constexpr std::string_view kName = "handler-thread";

    using PageHandler::PageHandler;

private:
    std::string Render(const PageRequest& request) const override;
};

}  // namespace pabochan
