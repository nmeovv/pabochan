#pragma once

#include <cstdint>
#include <functional>
#include <optional>
#include <string>
#include <string_view>

#include <userver/server/http/http_request.hpp>

#include "forms/form_tokens.hpp"
#include "store/site_store.hpp"
#include "web/handler.hpp"
#include "web/page_cache.hpp"
#include "web/page_context.hpp"
#include "web/visitor.hpp"

namespace pabochan {

struct PageRequest {
    userver::server::http::HttpRequest& http;
    Visitor visitor;
    const SiteData& site;
};

// Base of the HTML pages: identifies the visitor and turns errors into pages, as `wrap` and `fail` do in Go.
class PageHandler : public Handler {
public:
    PageHandler(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    std::string HandleRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const final;

protected:
    // Returns the body. NotFoundError and BusyError become pages with an explanation.
    virtual std::string Render(const PageRequest& request) const = 0;

    PageContext MakeContext(const PageRequest& request) const;

    // Runs later in another task, so it must own what it uses.
    using RenderPage = std::function<std::string(const PageContext&)>;

    bool KeepsWholePages() const { return cache_.KeepsWholePages(); }

    // Takes the finished page from the cache. The key must name everything that changes the page, apart from the visitor.
    std::string ServeWhole(const PageRequest& request, std::string_view key, RenderPage render) const;

private:
    std::string Fail(
        const PageRequest& request,
        userver::server::http::HttpStatus status,
        std::string_view heading,
        std::string_view text
    ) const;

    const PageSources sources_;
    PageCache& cache_;
    FormTokens& tokens_;
};

// A decimal number as strconv.ParseInt reads it.
std::optional<std::int64_t> ParseInt(std::string_view text);

}  // namespace pabochan
