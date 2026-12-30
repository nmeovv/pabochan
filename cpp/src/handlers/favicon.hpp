#pragma once

#include <string>
#include <string_view>

#include "web/handler.hpp"

namespace pabochan {

// GET /favicon.ico redirects to the versioned icon.
class Favicon final : public Handler {
public:
    static constexpr std::string_view kName = "handler-favicon";

    Favicon(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    std::string HandleRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const override;

private:
    const std::string icon_url_;
};

}  // namespace pabochan
