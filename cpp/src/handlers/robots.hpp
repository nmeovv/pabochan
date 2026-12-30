#pragma once

#include <string>
#include <string_view>

#include "web/handler.hpp"

namespace pabochan {

// GET /robots.txt
class Robots final : public Handler {
public:
    static constexpr std::string_view kName = "handler-robots";

    using Handler::Handler;

    std::string HandleRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const override;
};

}  // namespace pabochan
