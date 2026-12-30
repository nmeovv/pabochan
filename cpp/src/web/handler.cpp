#include "web/handler.hpp"

#include <stdexcept>

#include <userver/components/component.hpp>
#include <userver/http/content_type.hpp>

namespace pabochan {

namespace handlers = userver::server::handlers;

Handler::Handler(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : HttpHandlerBase(config, context)
{
    if (GetConfig().url_trailing_slash != handlers::UrlTrailingSlashOption::kStrictMatch) {
        throw std::runtime_error(config.Name() + ": set url_trailing_slash to strict-match");
    }
}

handlers::FormattedErrorData Handler::GetFormattedExternalErrorBody(const handlers::CustomHandlerException& error) const {
    auto body = error.GetExternalErrorBody();
    if (body.empty()) body = "Server error\n";
    return {std::move(body), userver::http::content_type::kTextPlain};
}

}  // namespace pabochan
