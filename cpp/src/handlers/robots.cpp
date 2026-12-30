#include "handlers/robots.hpp"

#include <userver/http/common_headers.hpp>
#include <userver/server/http/http_response.hpp>

#include "web/responses.hpp"

namespace pabochan {
namespace {

constexpr userver::http::headers::PredefinedHeader kCdnCacheControl{"CDN-Cache-Control"};

constexpr const char* kRules =
    "User-agent: *\n"
    "Disallow: /posts/\n"
    "Disallow: /staff\n"
    "Disallow: /captcha/\n"
    "Disallow: /events/\n"
    "Disallow: /media/yandex/\n"
    "Disallow: /*?post=\n"
    "\n"
    "User-agent: GPTBot\n"
    "User-agent: ClaudeBot\n"
    "User-agent: anthropic-ai\n"
    "User-agent: CCBot\n"
    "User-agent: Google-Extended\n"
    "User-agent: Bytespider\n"
    "User-agent: PerplexityBot\n"
    "User-agent: Amazonbot\n"
    "Disallow: /\n";

}  // namespace

std::string Robots::HandleRequest(
    userver::server::http::HttpRequest& request,
    userver::server::request::RequestContext&
) const {
    auto& response = request.GetHttpResponse();
    response.SetHeader(userver::http::headers::kContentType, std::string{kPlainText});
    response.SetHeader(userver::http::headers::kCacheControl, "public, max-age=3600");
    response.SetHeader(kCdnCacheControl, "public, max-age=3600");
    return kRules;
}

}  // namespace pabochan
