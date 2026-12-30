#pragma once

#include <string_view>

#include <userver/server/middlewares/http_middleware_base.hpp>

namespace pabochan {

// Adds the headers of Go's `secure`, and Vary, to every response, errors included.
class CommonHeaders final : public userver::server::middlewares::HttpMiddlewareBase {
public:
    static constexpr std::string_view kName = "common-headers";

    explicit CommonHeaders(const userver::server::handlers::HttpHandlerBase&) {}

private:
    void HandleRequest(userver::server::http::HttpRequest&, userver::server::request::RequestContext&) const override;
};

using CommonHeadersFactory = userver::server::middlewares::SimpleHttpMiddlewareFactory<CommonHeaders>;

}  // namespace pabochan
