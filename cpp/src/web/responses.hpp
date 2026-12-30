#pragma once

#include <string>
#include <string_view>

#include <userver/server/http/http_request.hpp>
#include <userver/server/http/http_status.hpp>

namespace pabochan {

inline constexpr std::string_view kPlainText = "text/plain; charset=utf-8";
inline constexpr std::string_view kHtml = "text/html; charset=utf-8";

// These set the status and headers as net/http does and return the body.
std::string PlainNotFound(userver::server::http::HttpRequest& request);
std::string PlainMethodNotAllowed(userver::server::http::HttpRequest& request, std::string_view allowed);
std::string Redirect(
    userver::server::http::HttpRequest& request,
    userver::server::http::HttpStatus status,
    std::string_view location
);

}  // namespace pabochan
