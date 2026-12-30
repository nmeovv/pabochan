#include "handlers/not_found.hpp"

#include "web/responses.hpp"

namespace pabochan {

std::string NotFound::HandleRequest(
    userver::server::http::HttpRequest& request,
    userver::server::request::RequestContext&
) const {
    using userver::server::http::HttpMethod;
    const auto method = request.GetMethod();
    if (method == HttpMethod::kGet || method == HttpMethod::kHead) return PlainNotFound(request);
    return PlainMethodNotAllowed(request, "GET, HEAD");
}

}  // namespace pabochan
