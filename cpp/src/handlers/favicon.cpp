#include "handlers/favicon.hpp"

#include <userver/components/component.hpp>
#include <userver/http/common_headers.hpp>
#include <userver/server/http/http_response.hpp>

#include "config/site.hpp"
#include "web/responses.hpp"

namespace pabochan {

Favicon::Favicon(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : Handler(config, context), icon_url_{context.FindComponent<SiteConfig>().GetSite().icon}
{}

std::string Favicon::HandleRequest(
    userver::server::http::HttpRequest& request,
    userver::server::request::RequestContext&
) const {
    request.GetHttpResponse().SetHeader(userver::http::headers::kCacheControl, "public, max-age=86400");
    return Redirect(request, userver::server::http::HttpStatus::kMovedPermanently, icon_url_);
}

}  // namespace pabochan
