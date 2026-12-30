#include "web/responses.hpp"

#include <fmt/format.h>

#include <userver/http/common_headers.hpp>
#include <userver/http/status_code.hpp>
#include <userver/server/http/http_response.hpp>

namespace pabochan {
namespace {

namespace headers = userver::http::headers;
using userver::server::http::HttpRequest;
using userver::server::http::HttpStatus;

std::string EscapeHtml(std::string_view text) {
    std::string out;
    out.reserve(text.size());
    for (const char c : text) {
        switch (c) {
            case '&': out += "&amp;"; break;
            case '<': out += "&lt;"; break;
            case '>': out += "&gt;"; break;
            case '"': out += "&#34;"; break;
            case '\'': out += "&#39;"; break;
            default: out += c;
        }
    }
    return out;
}

}  // namespace

std::string PlainNotFound(HttpRequest& request) {
    auto& response = request.GetHttpResponse();
    response.SetStatus(HttpStatus::kNotFound);
    response.SetHeader(headers::kContentType, std::string{kPlainText});
    return "404 page not found\n";
}

std::string PlainMethodNotAllowed(HttpRequest& request, std::string_view allowed) {
    auto& response = request.GetHttpResponse();
    response.SetStatus(HttpStatus::kMethodNotAllowed);
    response.SetHeader(headers::kAllow, std::string{allowed});
    response.SetHeader(headers::kContentType, std::string{kPlainText});
    return "Method Not Allowed\n";
}

std::string Redirect(HttpRequest& request, HttpStatus status, std::string_view location) {
    auto& response = request.GetHttpResponse();
    response.SetStatus(status);
    response.SetHeader(headers::kLocation, std::string{location});
    response.SetHeader(headers::kContentType, std::string{kHtml});
    return fmt::format("<a href=\"{}\">{}</a>.\n\n", EscapeHtml(location), userver::http::StatusCodeString(status));
}

}  // namespace pabochan
