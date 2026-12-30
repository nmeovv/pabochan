#include "web/visitor.hpp"

#include <string>

#include <userver/http/common_headers.hpp>
#include <userver/http/predefined_header.hpp>

namespace pabochan {
namespace {

constexpr userver::http::headers::PredefinedHeader kSecFetchDest{"Sec-Fetch-Dest"};

Lang DetectLang(const userver::server::http::HttpRequest& request) {
    const auto& cookie = request.GetCookie("lang");
    if (cookie == "en") return Lang::kEn;
    if (cookie == "ru") return Lang::kRu;

    std::string accept = request.GetHeader(userver::http::headers::kAcceptLanguage);
    for (auto& c : accept) c = (c >= 'A' && c <= 'Z') ? static_cast<char>(c - 'A' + 'a') : c;
    // A missing language is at npos, after any other.
    return accept.find("ru") < accept.find("en") ? Lang::kRu : Lang::kEn;
}

Theme DetectTheme(const userver::server::http::HttpRequest& request) {
    const auto& cookie = request.GetCookie("theme");
    if (cookie == "light") return Theme::kLight;
    if (cookie == "dark") return Theme::kDark;
    return Theme::kNone;
}

}  // namespace

Visitor Identify(const userver::server::http::HttpRequest& request) {
    return {
        .lang = DetectLang(request),
        .theme = DetectTheme(request),
        .framed = request.GetHeader(kSecFetchDest) == "iframe",
    };
}

}  // namespace pabochan
