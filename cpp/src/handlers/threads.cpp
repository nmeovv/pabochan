#include "handlers/threads.hpp"

#include <algorithm>
#include <utility>

#include <fmt/format.h>

#include "markup/markup.hpp"
#include "store/errors.hpp"
#include "store/threads.hpp"

namespace pabochan {
namespace {

constexpr int kDescriptionLength = 200;

std::string PreviewImage(const Post& opening) {
    if (opening.files.empty()) return {};
    const auto& file = opening.files.front();
    if (file.thumb_ext.empty() || file.spoiler) return {};
    return "/thumb/" + file.ThumbName();
}

std::int64_t PageNumber(const userver::server::http::HttpRequest& http) {
    if (!http.HasArg("page")) return 0;
    const auto number = ParseInt(http.GetArg("page"));
    if (!number || *number < 1) throw NotFoundError{};
    return *number;
}

// What the address of a thread page says.
struct ThreadAddress {
    std::string board;
    std::int64_t id{};
    std::int64_t number{};
};

std::string RenderThread(const PageContext& context, const ThreadAddress& address, std::int64_t reply) {
    const auto& settings = context.Data().settings;
    const auto number = address.number;
    const auto size = settings.thread_tail;

    const auto posts = context.GetFragment(
        fmt::format("thread/{}/{}/{}", address.id, number, size),
        [view = context.MakeView(),
         id = address.id,
         number,
         size,
         cluster = context.Sources().cluster,
         &store = context.Sources().store] {
            const auto data = store.Data();
            auto thread = LoadThreadPage(*cluster, data->settings, id, number, size);
            Fragment fragment;
            fragment.html = view::Posts(view, thread, static_cast<int>(number), size);
            if (!thread.posts.empty()) {
                fragment.description = Excerpt(thread.posts.front().body, kDescriptionLength);
                fragment.image = PreviewImage(thread.posts.front());
            }
            thread.posts = {};
            fragment.thread = std::move(thread);
            return fragment;
        }
    );

    const auto& thread = posts->thread;
    const auto& board = FindBoard(context.Data(), thread.board);
    if (address.board != board.slug) {
        auto path = fmt::format("/{}/{}", thread.board, thread.id);
        if (number != 0) path += fmt::format("?page={}", number);
        throw MovedError{path};
    }

    auto page = context.MakePage(view::PageTitle(thread));
    page.thread_id = thread.id;
    page.reactions = settings.reactions;
    page.accent = board.accent;
    page.current = board.slug;
    page.description = posts->description;
    if (!board.nsfw) page.image = posts->image;

    std::optional<view::Form> form;
    if (!thread.archived_at && !thread.locked) form = context.MakeForm(board, thread.id);
    if (form && reply > 0) form->body = fmt::format(">>{}\n", reply);
    return view::ThreadPage(
        page,
        board,
        thread,
        view::Pager{.number = static_cast<int>(number), .total = thread.Pages(size)},
        posts->html,
        form ? &*form : nullptr,
        settings.live
    );
}

bool IsVisibleBoard(const SiteData& data, std::string_view slug) {
    const auto found = std::ranges::find(data.boards, slug, &Board::slug);
    return found != data.boards.end() && !found->staff_only;
}

}  // namespace

std::string ThreadPage::Render(const PageRequest& request) const {
    const auto id = ParseInt(request.http.GetPathArg("thread"));
    // Links to single posts are not supported yet.
    if (!id || *id < 1 || request.http.HasArg("post")) throw NotFoundError{};
    ThreadAddress address{
        .board = request.http.GetPathArg("board"),
        .id = *id,
        .number = PageNumber(request.http),
    };

    // An unknown board leads to a redirect or an error, and its name must not get into a key.
    if (!KeepsWholePages() || request.http.HasArg("reply") || !IsVisibleBoard(request.site, address.board)) {
        return RenderThread(MakeContext(request), address, ParseInt(request.http.GetArg("reply")).value_or(0));
    }
    const auto key = fmt::format("thread/{}/{}/{}", address.board, address.id, address.number);
    return ServeWhole(request, key, [address = std::move(address)](const PageContext& context) {
        return RenderThread(context, address, 0);
    });
}

}  // namespace pabochan
