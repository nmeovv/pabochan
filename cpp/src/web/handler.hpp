#pragma once

#include <userver/server/handlers/http_handler_base.hpp>

namespace pabochan {

// Base of all handlers: requires strict trailing slashes and gives unexpected errors a plain text body.
class Handler : public userver::server::handlers::HttpHandlerBase {
public:
    Handler(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

protected:
    userver::server::handlers::FormattedErrorData GetFormattedExternalErrorBody(
        const userver::server::handlers::CustomHandlerException&
    ) const override;
};

}  // namespace pabochan
