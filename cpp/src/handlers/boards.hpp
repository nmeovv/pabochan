#pragma once

#include "web/page_handler.hpp"

namespace pabochan {

// GET /{board}/?page=
class BoardPage final : public PageHandler {
public:
    static constexpr std::string_view kName = "handler-board";

    using PageHandler::PageHandler;

private:
    std::string Render(const PageRequest& request) const override;
};

// GET /{board} adds the slash.
class BoardSlash final : public PageHandler {
public:
    static constexpr std::string_view kName = "handler-board-slash";

    using PageHandler::PageHandler;

private:
    std::string Render(const PageRequest& request) const override;
};

}  // namespace pabochan
