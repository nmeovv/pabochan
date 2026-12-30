#pragma once

#include <string_view>

#include "web/handler.hpp"

namespace pabochan {

// GET /static/{name} and /static/js/{version}/{name}. The version is not checked, as in Go.
class StaticFiles final : public Handler {
public:
    static constexpr std::string_view kName = "handler-static";
    static constexpr std::string_view kVersionedName = "handler-static-js";

    using Handler::Handler;

private:
    void HandleMaybeStreamRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const override;
};

// GET /static/icons/{name}
class StaticIcons final : public Handler {
public:
    static constexpr std::string_view kName = "handler-static-icons";

    using Handler::Handler;

private:
    void HandleMaybeStreamRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const override;
};

}  // namespace pabochan
