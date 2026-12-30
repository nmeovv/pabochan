#include <algorithm>

#include "view/form.hpp"
#include "view/html.hpp"
#include "view/layout.hpp"
#include "view/post.hpp"
#include "view/thread_parts.hpp"
#include "view/view.hpp"

namespace pabochan::view {
namespace {

void AppendPreview(std::string& out, Lang lang, PostWriter& writer, const Thread& thread, bool first) {
    Put(out, "<article class=\"thread", thread.locked || thread.archived_at ? " closed" : "", "\"><h2><a href=\"/",
        Esc{thread.board}, '/', thread.id, "\">", Esc{thread.subject}, "</a>");
    AppendThreadTags(out, lang, thread);
    out.append("</h2>");
    bool opening = true;
    for (const auto& post : thread.posts) {
        writer.Append(out, post, first && opening);
        if (opening) {
            out.append("<p class=\"links\">");
            if (const int omitted = thread.Omitted(); omitted > 0) {
                Put(out, Text(lang, "Omitted"), ' ', Esc{Plural(lang, omitted, "reply")}, ' ');
            }
            Put(out, "<a href=\"/", Esc{thread.board}, '/', thread.id, "\">", Text(lang, "Open thread"), "</a></p>");
        }
        opening = false;
    }
    out.append("</article>");
}

void AppendAccentClass(std::string& out, const std::vector<Board>& boards, std::string_view slug) {
    const auto it = std::find_if(boards.begin(), boards.end(), [&](const Board& b) { return b.slug == slug; });
    if (it != boards.end()) Put(out, "accent-", Esc{it->accent});
}

}  // namespace

void AppendThreadTags(std::string& out, Lang lang, const Thread& thread) {
    if (thread.topic) out.append("<span class=\"tag\">Telegram</span> ");
    if (thread.chat) {
        std::string label;
        AppendEscaped(label, Tr(lang, "Telegram chat"));
        AppendTelegramIcon(out, label);
    }
    if (thread.sticky) Put(out, "<span class=\"tag\">", Text(lang, "sticky"), "</span> ");
    if (thread.archived_at) {
        Put(out, "<span class=\"tag\">", Text(lang, "archived"), "</span>");
    } else if (thread.locked) {
        Put(out, "<span class=\"tag\">", Text(lang, "locked"), "</span>");
    }
}

void AppendPageLink(std::string& out, std::string_view path, std::string_view text, bool current) {
    Put(out, "<a href=\"", path, '"', current ? " aria-current=\"page\"" : "", '>', text, "</a>");
}

std::string Previews(const Context& context, const std::vector<Thread>& threads) {
    std::string out;
    if (threads.empty()) {
        Put(out, "<p class=\"empty\">", Text(context.lang, "No threads yet."), "</p>");
        return out;
    }
    std::size_t size = 0;
    for (const auto& thread : threads) {
        size += 1024;
        for (const auto& post : thread.posts) size += EstimatePost(post);
    }
    out.reserve(size);
    PostWriter writer{context};
    for (const auto& thread : threads) AppendPreview(out, context.lang, writer, thread, &thread == &threads.front());
    return out;
}

std::string Cards(
    const Context& context, const std::vector<Card>& cards, const std::vector<Board>& boards, bool show_board
) {
    const auto lang = context.lang;
    std::string out;
    if (cards.empty()) {
        Put(out, "<p class=\"empty\">", Text(lang, "No threads yet."), "</p>");
        return out;
    }
    out.reserve(64 + cards.size() * 1536);
    out.append("<ul class=\"cards\">");
    bool wanted = true;
    int position = 0;
    for (const auto& card : cards) {
        const auto& thread = card.thread;
        out.append("<li class=\"");
        AppendAccentClass(out, boards, thread.board);
        Put(out, "\"><a href=\"/", Esc{thread.board}, '/', thread.id, "\">");
        if (card.cover) {
            const bool priority = wanted && !card.cover->spoiler && !card.cover->thumb_ext.empty();
            if (priority) wanted = false;
            out.push_back(' ');
            AppendThumb(out, lang, *card.cover, position < 4, priority);
        } else {
            Put(out, "<span class=\"blank\" aria-hidden=\"true\">/", Esc{thread.board}, "/</span> ");
        }
        Put(out, "<strong>", Esc{thread.subject}, "</strong></a><p class=\"meta\">");
        if (show_board) Put(out, "<b class=\"slug\">/", Esc{thread.board}, "/</b> ");
        Put(out, "<abbr title=\"", Text(lang, "Replies"), "\">", Text(lang, "R"), "</abbr>:&nbsp;", thread.Replies(),
            " <abbr title=\"", Text(lang, "Files"), "\">", Text(lang, "F"), "</abbr>:&nbsp;", thread.file_count);
        AppendThreadTags(out, lang, thread);
        Put(out, "</p><p>", Esc{Excerpt(card.body, 140)}, "</p></li>");
        ++position;
    }
    out.append("</ul>");
    return out;
}

std::string BoardPage(
    const Page& page, const Board& board, int number, int total, std::string_view threads, const Form* form
) {
    const auto lang = page.context.lang;
    std::string out;
    out.reserve(20 * 1024 + threads.size());
    BeginLayout(out, page, page.live);
    Put(out, "<div class=\"banner\"><h1>/", Esc{board.slug}, "/ - ", Esc{board.title}, "</h1>");
    if (!board.description.empty()) Put(out, "<p>", Esc{board.description}, "</p>");
    out.append("</div><main id=\"content\">");
    if (form) {
        Put(out, "<details class=\"new-thread\"><summary>", Text(lang, "New thread"), "</summary>");
        AppendPostForm(out, lang, *form);
        out.append("</details>");
    }
    Put(out, "<nav class=\"links\" aria-label=\"", Text(lang, "Board view"), "\"><a href=\"/", Esc{board.slug},
        "/catalog\">", Text(lang, "Catalog"), "</a> <a href=\"#bottom\">", Text(lang, "Bottom"), "</a></nav>", threads,
        "<nav class=\"links pages\" id=\"bottom\" aria-label=\"", Text(lang, "Pages"), "\">");
    if (total > 1) {
        std::string path;
        std::string text;
        for (int n = 1; n <= total; ++n) {
            path.clear();
            text.clear();
            Put(text, n);
            Put(path, '/', Esc{board.slug}, '/');
            if (n != 1) Put(path, "?page=", n);
            AppendPageLink(out, path, text, n == number);
        }
    }
    const auto top = Text(lang, "Top");
    Put(out, "<a href=\"/", Esc{board.slug}, "/catalog\">", Text(lang, "Catalog"), "</a> <a href=\"#top\" aria-label=\"",
        top, "\">" PABOCHAN_GLYPH("M12 20V4m-7 7 7-7 7 7") "<span>", top, "</span></a></nav></main>");
    EndLayout(out, page);
    return out;
}

}  // namespace pabochan::view
