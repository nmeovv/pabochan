#include "web/page_context.hpp"

#include <algorithm>
#include <utility>

#include <fmt/format.h>

#include "store/errors.hpp"

namespace pabochan {

PageContext::PageContext(
    const PageSources& sources,
    const SiteData& data,
    Visitor visitor,
    PageCache& cache,
    FormTokens& tokens
)
    : sources_{sources}, data_{data}, visitor_{visitor}, cache_{&cache}, tokens_{&tokens}
{}

PageContext::PageContext(
    const PageSources& sources,
    const SiteData& data,
    Visitor visitor,
    const FormMarkers& markers
)
    : sources_{sources}, data_{data}, visitor_{visitor}, markers_{&markers}
{}

view::Context PageContext::MakeView() const {
    return {.lang = visitor_.lang, .zone = sources_.site.zone, .origin = sources_.site.base_url};
}

view::Page PageContext::MakePage(std::string title) const {
    const auto& settings = data_.settings;
    view::Page page;
    page.context = MakeView();
    page.theme = visitor_.theme;
    page.framed = visitor_.framed;
    page.site_name = sources_.site.name;
    page.css = sources_.site.css;
    page.js = sources_.site.js;
    page.icon = sources_.site.icon;
    page.title = std::move(title);
    page.boards = &data_.boards;
    page.players = settings.players;
    page.youtube_nocookie = settings.youtube_nocookie;
    page.search = settings.search;
    page.chat_feed = settings.chat_feed;
    page.releases = settings.releases;
    page.rooms = settings.rooms;
    return page;
}

FragmentPtr PageContext::GetFragment(std::string_view key, PageCache::Build build) const {
    if (!cache_) return std::make_shared<const Fragment>(build());
    return cache_->Get(fmt::format("{}/{}", LangName(visitor_.lang), key), std::move(build));
}

std::optional<view::Form> PageContext::MakeForm(const Board& board, std::int64_t thread_id) const {
    const auto& settings = data_.settings;
    if (board.read_only || !settings.posting) return std::nullopt;

    view::Form form;
    form.board = board;
    form.thread_id = thread_id;
    form.names = settings.names;
    form.icons = settings.icons;
    form.stickers = settings.stickers && !settings.sticker_pack.empty();
    form.files = settings.uploads && board.max_files > 0;
    form.audio_video = settings.audio_video;
    form.url_uploads = settings.url_uploads && form.files && settings.audio_video;
    form.polls = settings.polls;
    form.max_file_mb = settings.max_file_mb;
    // The adaptive mode asks only visitors it has seen misbehave, and here nobody can post.
    const bool needs_captcha = settings.captcha && !settings.Adaptive();
    form.stamp = markers_ ? markers_->stamp : tokens_->Stamp();
    if (needs_captcha) form.captcha_id = markers_ ? markers_->captcha_id : tokens_->IssueCaptcha();
    return form;
}

const Board& FindBoard(const SiteData& data, std::string_view slug) {
    const auto found = std::ranges::find(data.boards, slug, &Board::slug);
    if (found == data.boards.end() || found->staff_only) throw NotFoundError{};
    return *found;
}

std::string_view LangName(Lang lang) { return lang == Lang::kRu ? "ru" : "en"; }

}  // namespace pabochan
