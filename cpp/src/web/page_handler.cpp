#include "web/page_handler.hpp"

#include <charconv>
#include <exception>
#include <utility>

#include <fmt/format.h>

#include <userver/components/component.hpp>
#include <userver/engine/task/cancel.hpp>
#include <userver/http/common_headers.hpp>
#include <userver/logging/log.hpp>
#include <userver/server/http/http_response.hpp>
#include <userver/storages/postgres/component.hpp>

#include "i18n/i18n.hpp"
#include "store/errors.hpp"
#include "web/responses.hpp"

namespace pabochan {
namespace {

namespace headers = userver::http::headers;
using userver::server::http::HttpStatus;

constexpr std::string_view kWentWrong = "Something went wrong";

}  // namespace

PageHandler::PageHandler(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : Handler(config, context),
      sources_{
          .site = context.FindComponent<SiteConfig>().GetSite(),
          .store = context.FindComponent<SiteStore>(),
          .cluster = context.FindComponent<userver::components::Postgres>(kDatabaseComponent).GetCluster(),
      },
      cache_{context.FindComponent<PageCache>()},
      tokens_{context.FindComponent<FormTokens>()}
{}

std::string PageHandler::HandleRequest(
    userver::server::http::HttpRequest& http,
    userver::server::request::RequestContext&
) const {
    const auto data = sources_.store.Data();
    const PageRequest request{http, Identify(http), *data};
    http.GetHttpResponse().SetHeader(headers::kContentType, std::string{kHtml});
    try {
        return Render(request);
    } catch (const MovedError& moved) {
        return Redirect(http, HttpStatus::kSeeOther, moved.path);
    } catch (const NotFoundError&) {
        return Fail(
            request,
            HttpStatus::kNotFound,
            "Not found",
            "This page does not exist. The thread may have been deleted."
        );
    } catch (const BusyError&) {
        http.GetHttpResponse().SetHeader(headers::kRetryAfter, "60");
        return Fail(
            request,
            HttpStatus::kServiceUnavailable,
            kWentWrong,
            "The server is busy. Try again in a minute."
        );
    } catch (const std::exception& error) {
        if (userver::engine::current_task::ShouldCancel()) {
            return Fail(request, HttpStatus::kRequestTimeout, kWentWrong, "The request was cancelled.");
        }
        LOG_ERROR() << "request failed: " << http.GetRequestPath() << ": " << error;
        return Fail(request, HttpStatus::kInternalServerError, kWentWrong, "Server error. Try again.");
    }
}

PageContext PageHandler::MakeContext(const PageRequest& request) const {
    return {sources_, request.site, request.visitor, cache_, tokens_};
}

std::string PageHandler::ServeWhole(const PageRequest& request, std::string_view key, RenderPage render) const {
    const auto& visitor = request.visitor;
    const auto page = cache_.Get(
        fmt::format(
            "whole/{}/{}/{}/{}", LangName(visitor.lang), static_cast<int>(visitor.theme), visitor.framed, key
        ),
        [sources = sources_, visitor, render = std::move(render)] {
            const auto data = sources.store.Data();
            const FormMarkers markers;
            return SplitPage(render(PageContext{sources, *data, visitor, markers}), markers);
        }
    );
    return FillPage(*page, tokens_);
}

std::string PageHandler::Fail(
    const PageRequest& request,
    HttpStatus status,
    std::string_view heading,
    std::string_view text
) const {
    auto& response = request.http.GetHttpResponse();
    response.SetStatus(status);
    const auto lang = request.visitor.lang;
    if (request.http.GetHeader(headers::kAccept) == "application/json") {
        response.SetHeader(headers::kContentType, "application/json");
        return fmt::format("{{\"error\":\"{}\"}}\n", Tr(lang, text));  // the texts need no escaping
    }
    return view::MessagePage(MakeContext(request).MakePage(std::string{Tr(lang, heading)}), heading, text);
}

std::optional<std::int64_t> ParseInt(std::string_view text) {
    if (text.starts_with('+')) {
        text.remove_prefix(1);
        if (text.starts_with('-')) return std::nullopt;
    }
    std::int64_t number{};
    const auto* end = text.data() + text.size();
    const auto [stop, error] = std::from_chars(text.data(), end, number);
    if (error != std::errc{} || stop != end) return std::nullopt;
    return number;
}

}  // namespace pabochan
