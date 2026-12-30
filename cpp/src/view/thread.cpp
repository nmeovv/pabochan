#include <algorithm>

#include "view/form.hpp"
#include "view/html.hpp"
#include "view/layout.hpp"
#include "view/post.hpp"
#include "view/thread_parts.hpp"
#include "view/view.hpp"

namespace pabochan::view {
namespace {

// Page 0 holds the newest replies.
void AppendThreadPath(std::string& out, const Thread& thread, int number) {
    Put(out, '/', Esc{thread.board}, '/', thread.id);
    if (number != 0) Put(out, "?page=", number);
}

// The first page, the last one and the neighbours of the current one, with gaps between them.
void AppendPages(std::string& out, Lang lang, const Thread& thread, const Pager& pager) {
    if (pager.total <= 1) return;
    constexpr int kAround = 2;
    const int current = pager.number == 0 ? pager.total : pager.number;
    Put(out, "<nav class=\"links pages\" aria-label=\"", Text(lang, "Thread pages"), "\">");
    std::string path;
    std::string text;
    bool gap = false;
    for (int n = 1; n <= pager.total; ++n) {
        if (n != 1 && n != pager.total && (n < current - kAround || n > current + kAround)) {
            if (!gap) out.append("<span>…</span>");
            gap = true;
            continue;
        }
        gap = false;
        path.clear();
        text.clear();
        AppendThreadPath(path, thread, n);
        Put(text, n);
        AppendPageLink(out, path, text, n == pager.number);
    }
    path.clear();
    text.clear();
    AppendThreadPath(path, thread, 0);
    Put(text, Text(lang, "Latest"));
    AppendPageLink(out, path, text, pager.number == 0);
    out.append("</nav>");
}

void AppendJumpLinks(std::string& out, const Page& page, const Thread& thread, const Pager& pager, bool form) {
    const auto lang = page.context.lang;
    const auto top = Text(lang, "Top");
    Put(out, "<nav class=\"jump links\" aria-label=\"", Text(lang, "Thread controls"),
        "\"><a href=\"#top\" aria-label=\"", top, "\">" PABOCHAN_GLYPH("M12 20V4m-7 7 7-7 7 7") "<span>", top,
        "</span></a> ");
    if (thread.chat && page.chat_feed && pager.number != 0) {
        out.append("<a href=\"");
        AppendThreadPath(out, thread, 0);
        Put(out, "\">", Text(lang, "Latest"), "</a> ");
    } else {
        const auto bottom = Text(lang, "Bottom");
        Put(out, "<a href=\"#bottom\" aria-label=\"", bottom,
            "\">" PABOCHAN_GLYPH("M12 4v16m-7-7 7 7 7-7") "<span>", bottom, "</span></a> ");
    }
    out.append("<a href=\"#reply\" class=\"unread\" aria-live=\"polite\" hidden></a> ");
    if (form) {
        const auto reply = Text(lang, "Reply");
        Put(out, "<a href=\"#reply\" class=\"respond\" aria-label=\"", reply,
            "\">" PABOCHAN_GLYPH("M4 20h4L21 7l-4-4L4 16zM14 6l4 4") "<span>", reply, "</span></a>");
    }
    out.append("</nav>");
}

}  // namespace

std::string PageTitle(const Thread& thread) { return thread.subject + " · /" + thread.board + "/"; }

std::string Posts(const Context& context, const Thread& thread, int number, int size) {
    std::size_t estimate = 256;
    for (const auto& post : thread.posts) estimate += EstimatePost(post);
    std::string out;
    out.reserve(estimate);
    PostWriter writer{context};
    bool opening = true;
    for (const auto& post : thread.posts) {
        writer.Append(out, post, opening);
        if (opening) {
            const int earlier = number == 0 ? std::max(0, thread.Replies() - size) : (number - 1) * size;
            if (earlier > 0) {
                out.append("<p class=\"links\"><a href=\"");
                AppendThreadPath(out, thread, (earlier + size - 1) / size);
                Put(out, "\" data-earlier>", Text(context.lang, "Omitted"), ": ", earlier, "</a></p>");
            }
        }
        opening = false;
    }
    return out;
}

std::string ThreadPage(
    const Page& page,
    const Board& board,
    const Thread& thread,
    const Pager& pager,
    std::string_view posts,
    const Form* form,
    bool live
) {
    const auto lang = page.context.lang;
    const bool updates = live && pager.number == 0 && !thread.archived_at;
    std::string out;
    out.reserve(24 * 1024 + posts.size());
    BeginLayout(out, page, updates);
    Put(out, "<div class=\"banner small\"><p><a href=\"/", Esc{board.slug}, "/\">/", Esc{board.slug}, "/ - ",
        Esc{board.title},
        "</a></p></div><main id=\"content\" class=\"discussion\"><div class=\"feed\"><nav class=\"links\" aria-label=\"",
        Text(lang, "Navigation"), "\"><a href=\"/", Esc{board.slug}, "/\">", Text(lang, "Back"), "</a> <a href=\"/",
        Esc{board.slug}, "/catalog\">", Text(lang, "Catalog"),
        "</a> <button type=\"button\" class=\"gallery-toggle\" hidden aria-pressed=\"false\">", Text(lang, "Gallery"),
        "</button> <span class=\"count\">", Esc{Plural(lang, thread.Replies(), "reply")}, "</span></nav>");
    AppendPages(out, lang, thread, pager);
    Put(out, "<article class=\"thread", form ? "" : " closed", "\" data-thread=\"", thread.id, '"',
        thread.chat && page.chat_feed && !thread.archived_at ? " data-chat-feed" : "", " data-replies=\"",
        thread.Replies(), '"', pager.number == 0 ? " data-newest" : "", updates ? " data-live" : "", "><h1>",
        Esc{thread.subject});
    AppendThreadTags(out, lang, thread);
    Put(out, "</h1>", posts, "</article>");
    AppendPages(out, lang, thread, pager);
    out.append("<div id=\"bottom\"></div>");
    AppendJumpLinks(out, page, thread, pager, form != nullptr);
    out.append("</div><div id=\"reply\">");
    if (form) {
        AppendPostForm(out, lang, *form);
    } else {
        Put(out, "<p class=\"empty\">",
            Text(lang, thread.archived_at ? "This thread is archived. It will be deleted a week after it was closed."
                                          : "You cannot reply in this thread."),
            "</p>");
    }
    out.append("</div></main>");
    EndLayout(out, page);
    return out;
}

}  // namespace pabochan::view
