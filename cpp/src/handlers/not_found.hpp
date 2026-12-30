#pragma once

#include <string>
#include <string_view>

#include "web/handler.hpp"

namespace pabochan {

// Everything no other handler takes. Otherwise userver answers before the middlewares add our headers.
class NotFound final : public Handler {
public:
    static constexpr std::string_view kName = "handler-not-found";

    using Handler::Handler;

    std::string HandleRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const override;
};

}  // namespace pabochan
