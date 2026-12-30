#include "web/common_headers.hpp"

#include <string>

#include <userver/http/common_headers.hpp>
#include <userver/server/http/http_response.hpp>

namespace pabochan {
namespace {

using userver::http::headers::PredefinedHeader;

constexpr PredefinedHeader kContentSecurityPolicy{"Content-Security-Policy"};
constexpr PredefinedHeader kContentTypeOptions{"X-Content-Type-Options"};
constexpr PredefinedHeader kReferrerPolicy{"Referrer-Policy"};
constexpr PredefinedHeader kOpenerPolicy{"Cross-Origin-Opener-Policy"};
constexpr PredefinedHeader kResourcePolicy{"Cross-Origin-Resource-Policy"};
constexpr PredefinedHeader kPermissionsPolicy{"Permissions-Policy"};

constexpr const char* kContentPolicy =
    "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; "
    "media-src 'self' https://video.twimg.com https://i.imgur.com; font-src 'self'; "
    "connect-src 'self'; frame-src 'self' https://www.youtube.com https://www.youtube-nocookie.com "
    "https://open.spotify.com; form-action 'self' https://lens.google.com https://www.google.com; "
    "base-uri 'none'; frame-ancestors 'self'; "
    "require-trusted-types-for 'script'; trusted-types board";

}  // namespace

void CommonHeaders::HandleRequest(
    userver::server::http::HttpRequest& request,
    userver::server::request::RequestContext& context
) const {
    Next(request, context);

    auto& response = request.GetHttpResponse();
    response.SetHeader(kContentSecurityPolicy, kContentPolicy);
    response.SetHeader(kContentTypeOptions, "nosniff");
    response.SetHeader(kReferrerPolicy, "same-origin");
    response.SetHeader(kOpenerPolicy, "same-origin");
    response.SetHeader(kResourcePolicy, "same-origin");
    response.SetHeader(kPermissionsPolicy, "camera=(), microphone=(), geolocation=()");
    response.SetHeader(userver::http::headers::kVary, "Accept-Encoding");
    if (!response.HasHeader(userver::http::headers::kCacheControl)) {
        response.SetHeader(userver::http::headers::kCacheControl, "private, no-cache");
    }
}

}  // namespace pabochan
