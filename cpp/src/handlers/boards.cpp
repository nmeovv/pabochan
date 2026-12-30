#include "handlers/boards.hpp"

#include <fmt/format.h>

#include "store/errors.hpp"
#include "store/threads.hpp"
#include "web/responses.hpp"

namespace pabochan {

namespace {

std::string RenderBoard(const PageContext& context, std::string_view slug, std::int64_t number) {
    const auto& board = FindBoard(context.Data(), slug);
    const auto threads = context.GetFragment(
        fmt::format("board/{}/{}", board.slug, number),
        [view = context.MakeView(),
         slug = board.slug,
         number,
         cluster = context.Sources().cluster,
         &store = context.Sources().store] {
            const auto data = store.Data();
            const auto page = LoadBoardPage(*cluster, data->settings, slug, number);
            return Fragment{.html = view::Previews(view, page.threads), .pages = page.total_pages};
        }
    );

    const auto form = context.MakeForm(board, 0);
    auto page = context.MakePage(fmt::format("/{}/ {}", board.slug, board.title));
    page.accent = board.accent;
    page.current = board.slug;
    page.description = board.description;
    page.reactions = context.Data().settings.reactions;
    return view::BoardPage(
        page, board, static_cast<int>(number), threads->pages, threads->html, form ? &*form : nullptr
    );
}

}  // namespace

std::string BoardPage::Render(const PageRequest& request) const {
    const auto& board = FindBoard(request.site, request.http.GetPathArg("board"));
    std::int64_t number = 1;
    if (const auto& text = request.http.GetArg("page"); !text.empty()) {
        const auto parsed = ParseInt(text);
        if (!parsed) throw NotFoundError{};
        number = *parsed;
    }
    if (!KeepsWholePages()) return RenderBoard(MakeContext(request), board.slug, number);
    return ServeWhole(
        request,
        fmt::format("board/{}/{}", board.slug, number),
        [slug = board.slug, number](const PageContext& context) { return RenderBoard(context, slug, number); }
    );
}

std::string BoardSlash::Render(const PageRequest& request) const {
    const auto& board = FindBoard(request.site, request.http.GetPathArg("board"));
    return Redirect(
        request.http,
        userver::server::http::HttpStatus::kMovedPermanently,
        fmt::format("/{}/", board.slug)
    );
}

}  // namespace pabochan
