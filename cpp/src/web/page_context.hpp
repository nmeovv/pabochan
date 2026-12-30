#pragma once

#include <cstdint>
#include <optional>
#include <stdexcept>
#include <string>
#include <string_view>

#include <userver/storages/postgres/postgres_fwd.hpp>

#include "config/site.hpp"
#include "forms/form_tokens.hpp"
#include "store/site_store.hpp"
#include "view/view.hpp"
#include "web/page_cache.hpp"
#include "web/visitor.hpp"
#include "web/whole_page.hpp"

namespace pabochan {

// The page has another address.
struct MovedError final : std::runtime_error {
    explicit MovedError(std::string new_path) : std::runtime_error("moved"), path{std::move(new_path)} {}

    std::string path;
};

// Where pages get their data. All of it is older than the page cache, so builds may keep a copy.
struct PageSources {
    const Site& site;
    const SiteStore& store;
    userver::storages::postgres::ClusterPtr cluster;
};

// What the rendering of one page may use. It knows nothing of the request, so it also works in a build of the cache.
class PageContext final {
public:
    // For one visitor: takes the shared parts from the cache and gives the form its own values.
    PageContext(const PageSources&, const SiteData&, Visitor, PageCache&, FormTokens&);

    // For the cache of whole pages: builds the parts at once and puts markers into the form.
    PageContext(const PageSources&, const SiteData&, Visitor, const FormMarkers&);

    const PageSources& Sources() const { return sources_; }
    const SiteData& Data() const { return data_; }
    Lang GetLang() const { return visitor_.lang; }

    view::Context MakeView() const;
    view::Page MakePage(std::string title) const;

    // `build` may run later in another task, so it must own what it uses, apart from the parts of PageSources.
    FragmentPtr GetFragment(std::string_view key, PageCache::Build build) const;

    // Empty when visitors may not post here.
    std::optional<view::Form> MakeForm(const Board& board, std::int64_t thread_id) const;

private:
    const PageSources& sources_;
    const SiteData& data_;
    const Visitor visitor_;
    PageCache* const cache_{};
    FormTokens* const tokens_{};
    const FormMarkers* const markers_{};
};

// Throws NotFoundError for boards that visitors may not see.
const Board& FindBoard(const SiteData& data, std::string_view slug);

std::string_view LangName(Lang lang);

}  // namespace pabochan
