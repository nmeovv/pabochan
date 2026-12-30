#include "view/layout.hpp"

#include <algorithm>

#include "view/format.hpp"
#include "view/html.hpp"
#include "view/icons.hpp"

namespace pabochan::view {
namespace {

constexpr std::string_view kCurrent = " aria-current=\"page\"";

bool HasVisibleBoards(const Page& page) {
    return page.boards &&
           std::any_of(page.boards->begin(), page.boards->end(), [](const Board& b) { return !b.staff_only; });
}

void AppendBoardLink(std::string& out, std::string_view slug, std::string_view title, std::string_view current) {
    Put(out, "<a href=\"/", Esc{slug}, "/\" title=\"", Esc{title}, "\" aria-label=\"/", Esc{slug}, "/ ", Esc{title}, '"');
    if (slug == current) out.append(kCurrent);
    Put(out, '>', Esc{slug}, "</a>");
}

void AppendHead(std::string& out, const Page& page, bool live) {
    const auto lang = page.context.lang;
    Put(out, "<!doctype html><html lang=\"", lang == Lang::kEn ? "en" : "ru", '"');
    if (page.theme != Theme::kNone) {
        Put(out, " data-theme=\"", page.theme == Theme::kLight ? "light" : "dark", '"');
    }
    out.append(
        "><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1, "
        "viewport-fit=cover, interactive-widget=resizes-content\"><meta name=\"color-scheme\" content=\"light dark\">"
        "<title>"
    );
    if (!page.title.empty()) Put(out, Esc{page.title}, " · ");
    Put(out, Esc{page.site_name}, "</title>");
    if (!page.description.empty()) {
        Put(out, "<meta name=\"description\" content=\"", Esc{page.description},
            "\"><meta property=\"og:title\" content=\"", Esc{page.title},
            "\"><meta property=\"og:description\" content=\"", Esc{page.description}, "\">");
    }
    if (!page.image.empty()) {
        Put(out, "<meta property=\"og:image\" content=\"", Esc{page.context.origin}, Esc{page.image}, "\">");
    }
    out.append("<link rel=\"icon\" href=\"");
    AppendUrl(out, page.icon);
    out.append("\" type=\"image/svg+xml\"><link rel=\"stylesheet\" href=\"");
    AppendUrl(out, page.css);
    out.append("\">");
    if (constexpr std::string_view kApp = "app.js"; live && page.js.ends_with(kApp)) {
        std::string module(page.js.substr(0, page.js.size() - kApp.size()));
        module.append("live.js");
        out.append("<link rel=\"modulepreload\" href=\"");
        AppendUrl(out, module);
        out.append("\">");
    }
    out.append("<script type=\"module\" src=\"");
    AppendUrl(out, page.js);
    out.append("\"></script></head>");
}

void AppendSearchLink(std::string& out, const Page& page) {
    out.append("<a class=\"search-link\" href=\"/posts/search");
    if (page.thread_id > 0) {
        Put(out, "?scope=thread&amp;thread=", page.thread_id);
    } else if (!page.current.empty() && page.current != "rooms") {
        Put(out, "?scope=", Esc{page.current});
    }
    const auto label = Text(page.context.lang, "Search");
    Put(out, "\" aria-label=\"", label, "\" title=\"", label,
        "\">" PABOCHAN_GLYPH("M20 20l-5-5M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0") "</a> ");
}

void AppendHeader(std::string& out, const Page& page) {
    const auto lang = page.context.lang;
    Put(out, "<a class=\"skip\" href=\"#content\">", Text(lang, "Skip to content"),
        "</a><header class=\"top\"><a class=\"home\" href=\"/\" aria-label=\"", Esc{page.site_name}, "\"><img src=\"");
    AppendUrl(out, page.icon);
    Put(out, "\" width=\"24\" height=\"24\" alt=\"\"></a><nav class=\"boards\" aria-label=\"", Text(lang, "Boards"),
        "\"><span>");
    AppendBoardLink(out, "all", Tr(lang, "All boards"), page.current);
    out.append("</span> ");
    if (HasVisibleBoards(page)) {
        out.append("<span>");
        for (const auto& board : *page.boards) {
            if (!board.staff_only) AppendBoardLink(out, board.slug, board.title, page.current);
        }
        out.append("</span>");
    }
    out.append("</nav>");
    if (page.rooms) {
        const auto label = Text(lang, "Rooms");
        Put(out, "<a class=\"rooms-link\" href=\"/rooms/\" title=\"", label, "\" aria-label=\"", label, '"',
            page.current == "rooms" ? kCurrent : "",
            ">" PABOCHAN_GLYPH("M3 5h18v12H3zM8 21h8M10 8.5v5l4-2.5z") "</a> ");
    }
    if (page.releases) {
        const auto label = Text(lang, "Releases");
        Put(out, "<a class=\"releases-link\" href=\"/releases/\" title=\"", label, "\" aria-label=\"", label, '"',
            page.current == "releases" ? kCurrent : "",
            ">" PABOCHAN_GLYPH("M4 5h16v16H4zM4 10h16M8 2.5V7m8-4.5V7M11 18.500v-5l3-.8v4.500M11 18.500a1 1 0 1 1-2 0 "
                               "1 1 0 0 1 2 0") "</a> ");
    }
    if (page.search) AppendSearchLink(out, page);
    const bool english = lang == Lang::kEn;
    Put(out, "<details class=\"lang-switch\"><summary aria-label=\"", Text(lang, "Language"), "\">",
        english ? "EN " : "RU ",
        "<span>▾</span></summary><form method=\"post\" action=\"/lang\"><button name=\"lang\" value=\"ru\"",
        english ? "" : " aria-current", ">Русский</button> <button name=\"lang\" value=\"en\"",
        english ? " aria-current" : "", ">English</button></form></details> ");
    const auto work_mode = Text(lang, "Work mode");
    Put(out, "<button type=\"button\" class=\"work-mode\" hidden title=\"", work_mode, "\" aria-label=\"", work_mode,
        "\">" PABOCHAN_GLYPH("M3 3l18 18M9 5q8-2 13 7l-3 4M6 6l-4 6q6 10 15 6M9 9a4 4 0 0 0 6 6") "</button> ");
    const auto toggle = Text(lang, "Toggle theme");
    Put(out, "<label class=\"theme\" title=\"", toggle, "\"><input type=\"checkbox\"",
        page.theme == Theme::kLight ? " checked" : "", " aria-label=\"", toggle,
        "\"><span class=\"moon\">" PABOCHAN_GLYPH("M12 3a9 9 0 1 0 9 9 7 7 0 0 1-9-9z"
        ) "</span><span class=\"sun\">" PABOCHAN_GLYPH("M12 3v2m0 14v2M4.9 4.9l1.4 1.4m11.4 11.4 1.4 1.4M3 12h2m14 "
                                                       "0h2M4.9 19.1l1.4-1.4m11.4-11.4 1.4-1.4M16 12a4 4 0 1 1-8 0 4 4 "
                                                       "0 0 1 8 0") "</span></label></header>");
}

void AppendReactionPicker(std::string& out, Lang lang) {
    Put(out, "<form class=\"choices\" id=\"react\" method=\"post\" aria-label=\"", Text(lang, "Add reaction"),
        "\" popover>");
    for (const auto emoji : kReactionChoices) {
        Put(out, "<button name=\"emoji\" value=\"", emoji, "\">", emoji, "</button> ");
    }
    Put(out, "<small>", Text(lang, "Click again to remove."), "</small></form>");
}

void AppendDirectory(std::string& out, const Page& page) {
    const auto lang = page.context.lang;
    Put(out, "<section class=\"panel directory\"><h2>", Text(lang, "Boards"), "</h2><ul>");
    for (const auto& board : *page.boards) {
        if (board.staff_only) continue;
        Put(out, "<li class=\"accent-", Esc{board.accent}, "\"><a href=\"/", Esc{board.slug}, "/\"><b class=\"slug\">/",
            Esc{board.slug}, "/</b> ", Esc{board.title}, "</a> ");
        if (board.nsfw) out.append("<span class=\"tag\">18+</span> ");
        if (!board.description.empty()) Put(out, "<small>", Esc{board.description}, "</small>");
        out.append("</li>");
    }
    out.append("</ul></section>");
}

constexpr std::size_t kFrameSize = 12 * 1024;

}  // namespace

void BeginLayout(std::string& out, const Page& page, bool live) {
    AppendHead(out, page, live);
    Put(out, "<body", page.players ? " data-players" : "", page.youtube_nocookie ? " data-yt-nocookie" : "",
        page.framed ? " data-framed" : "", " id=\"top\" class=\"accent-",
        page.accent.empty() ? Esc{"rose"} : Esc{page.accent}, "\">");
    AppendHeader(out, page);
}

void EndLayout(std::string& out, const Page& page) {
    if (page.reactions) AppendReactionPicker(out, page.context.lang);
    out.append("</body></html>");
}

void AppendTelegramIcon(std::string& out, std::string_view label) {
    Put(out, "<span class=\"chat\" role=\"img\" aria-label=\"", label, "\" title=\"", label,
        "\">" PABOCHAN_GLYPH("M21 4 3 11l6 2 2 6 3-4 5 4zM9 13l7-5") "</span>");
}

std::string HomePage(const Page& page, std::string_view latest, const std::optional<std::string_view>& upcoming) {
    const auto lang = page.context.lang;
    std::string out;
    out.reserve(kFrameSize + latest.size() + (upcoming ? upcoming->size() : 0));
    BeginLayout(out, page, page.live);
    Put(out, "<div class=\"banner\"><h1>", Esc{page.site_name}, "</h1><p>",
        Text(lang, "Anonymous imageboard about K-pop and everything else"), "</p></div><main id=\"content\">");
    if (HasVisibleBoards(page)) AppendDirectory(out, page);
    if (!page.boards || page.boards->empty()) {
        Put(out, "<p class=\"empty\">", Text(lang, "No boards yet. An admin creates them in the "),
            "<a href=\"/staff/boards\">", Text(lang, "panel"), "</a>.</p>");
    }
    if (upcoming) {
        Put(out, "<section class=\"panel\"><h2>", Text(lang, "Upcoming releases"), "</h2>", *upcoming,
            "<p class=\"links\"><a href=\"/releases/\">", Text(lang, "All releases"), "</a></p></section>");
    }
    Put(out, "<section class=\"panel\"><h2>", Text(lang, "Active threads"), "</h2>", latest,
        "<p class=\"links\"><a href=\"/all/\">", Text(lang, "All boards feed"), "</a> <a href=\"/all/catalog\">",
        Text(lang, "Global catalog"), "</a></p></section></main>");
    EndLayout(out, page);
    return out;
}

std::string MessagePage(const Page& page, std::string_view heading, std::string_view text) {
    const auto lang = page.context.lang;
    std::string out;
    out.reserve(kFrameSize);
    BeginLayout(out, page, page.live);
    Put(out, "<main id=\"content\"><section class=\"narrow\"><h1>", Text(lang, heading), "</h1><p>", Text(lang, text),
        "</p><p class=\"links\"><a href=\"/\">", Text(lang, "Home"), "</a></p></section></main>");
    EndLayout(out, page);
    return out;
}

}  // namespace pabochan::view
