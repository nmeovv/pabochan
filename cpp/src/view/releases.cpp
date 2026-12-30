#include <algorithm>
#include <functional>
#include <span>

#include "view/format.hpp"
#include "view/html.hpp"
#include "view/layout.hpp"
#include "view/view.hpp"

namespace pabochan::view {
namespace {

using std::chrono::sys_days;

constexpr int kMaxQuery = 100;

// ReleaseFilter.Path, escaped. The keys go in the order of url.Values.Encode.
void AppendFilterPath(std::string& out, const ReleaseFilter& filter) {
    out.append("/releases/?");
    std::string_view separator;
    const auto add = [&](std::string_view name, std::int64_t value) {
        if (value == 0) return;
        Put(out, separator, name, value);
        separator = "&amp;";
    };
    add("artist=", filter.artist_id);
    add("month=", filter.month);
    add("year=", filter.year);
}

ReleaseFilter ShiftMonth(ReleaseFilter filter, int by) {
    const auto at = std::chrono::year{filter.year} / std::chrono::month{static_cast<unsigned>(filter.month)} +
                    std::chrono::months{by};
    filter.year = static_cast<int>(at.year());
    filter.month = static_cast<int>(static_cast<unsigned>(at.month()));
    return filter;
}

// How many releases already came out in the month that is still going on.
std::size_t CountPast(const std::vector<Release>& found, bool current_month, sys_days today) {
    if (!current_month) return 0;
    const auto next = std::find_if(found.begin(), found.end(), [&](const Release& r) { return r.day >= today; });
    return static_cast<std::size_t>(next - found.begin());
}

void AppendOption(std::string& out, std::int64_t value, std::string_view text, std::int64_t chosen) {
    out.append("<option value=\"");
    if (value != 0) Put(out, value);
    Put(out, '"', value == chosen ? " selected" : "", '>', Esc{text}, "</option>");
}

void AppendYears(std::string& out, std::vector<int> years, int chosen) {
    if (chosen != 0 && std::find(years.begin(), years.end(), chosen) == years.end()) {
        years.push_back(chosen);
        std::sort(years.begin(), years.end(), std::greater<>{});
    }
    std::string text;
    for (const int year : years) {
        text.clear();
        Put(text, year);
        AppendOption(out, year, text, chosen);
    }
}

void AppendFilterTitle(std::string& out, Lang lang, const ReleaseFilter& filter) {
    if (filter.month != 0) out.append(MonthName(lang, filter.month));
    if (filter.OneMonth()) out.push_back(' ');
    if (filter.year != 0) Put(out, filter.year);
    if (filter.month == 0 && filter.year == 0) Put(out, Text(lang, "All time"));
}

void AppendFilterForm(
    std::string& out,
    Lang lang,
    const ReleaseFilter& filter,
    const std::vector<int>& years,
    const std::vector<ReleaseArtist>& artists,
    bool open
) {
    const auto search = Text(lang, "Search");
    Put(out,
        "<form class=\"release-search-form\" action=\"/releases/\"><input type=\"search\" name=\"q\" value=\"\" "
        "maxlength=\"",
        kMaxQuery, "\" placeholder=\"", Text(lang, "Artist, album or track"), "\" aria-label=\"", search,
        "\"> <button>", search, "</button></form><details class=\"filter\"", open ? " open" : "", "><summary>",
        Text(lang, "Filter"),
        "</summary><form class=\"release-filter\" action=\"/releases/\" data-auto-submit><label>", Text(lang, "Artist"),
        " <select name=\"artist\">");
    AppendOption(out, 0, Tr(lang, "All artists"), filter.artist_id);
    for (const auto& artist : artists) AppendOption(out, artist.id, artist.name, filter.artist_id);
    Put(out, "</select></label> <label>", Text(lang, "Month"), " <select name=\"month\">");
    AppendOption(out, 0, Tr(lang, "All months"), filter.month);
    for (int month = 1; month <= 12; ++month) AppendOption(out, month, MonthName(lang, month), filter.month);
    Put(out, "</select></label> <label>", Text(lang, "Year"), " <select name=\"year\">");
    AppendOption(out, 0, Tr(lang, "All years"), filter.year);
    AppendYears(out, years, filter.year);
    Put(out, "</select></label> <button>", Text(lang, "Show"), "</button></form></details>");
}

void AppendMonths(std::string& out, Lang lang, const ReleaseFilter& filter, bool filtered) {
    Put(out, "<nav class=\"links months\" aria-label=\"", Text(lang, "Month"), "\">");
    if (filter.OneMonth()) {
        const auto before = ShiftMonth(filter, -1);
        out.append("<a href=\"");
        AppendFilterPath(out, before);
        Put(out, "\" rel=\"prev\">← ", MonthName(lang, before.month), "</a>");
    }
    out.append("<h2>");
    AppendFilterTitle(out, lang, filter);
    out.append("</h2>");
    if (filter.OneMonth()) {
        const auto after = ShiftMonth(filter, 1);
        out.append("<a href=\"");
        AppendFilterPath(out, after);
        Put(out, "\" rel=\"next\">", MonthName(lang, after.month), " →</a> ");
    }
    if (filtered) Put(out, "<a href=\"/releases/\">", Text(lang, "Current month"), "</a>");
    out.append("</nav>");
}

void AppendRelease(std::string& out, Lang lang, const Release& release) {
    out.append("<li>");
    if (!release.cover.empty()) {
        Put(out, "<img src=\"/releases/cover/", Esc{release.cover},
            "\" width=\"48\" height=\"48\" alt=\"\" loading=\"lazy\" decoding=\"async\">");
    } else {
        out.append("<span class=\"no-cover\" aria-hidden=\"true\">♪</span>");
    }
    out.append("<div><span class=\"name\">");
    if (!release.artist_ids.empty()) {
        out.append("<a href=\"");
        AppendFilterPath(out, {.artist_id = release.artist_ids.front()});
        Put(out, "\">", Esc{release.artist}, "</a> ");
    } else {
        Put(out, Esc{release.artist}, ' ');
    }
    Put(out, "-  <strong>", Esc{release.title}, "</strong> ");
    if (!release.kind.empty()) Put(out, "<small>", Esc{release.kind}, "</small>");
    out.append("</span> ");
    if (!release.track.empty()) {
        Put(out, "<small class=\"track\">", Text(lang, "Track:"), ' ', Esc{release.track}, "</small> ");
    }
    out.append("<small class=\"when\">");
    if (release.at) {
        AppendKoreanHour(out, *release.at);
        Put(out, ' ', Text(lang, "KST"), " <time datetime=\"");
        AppendTimestamp(out, *release.at);
        out.append("\" data-korean-day=\"");
        AppendDate(out, release.day);
        out.append("\" hidden></time>");
    } else {
        Put(out, Text(lang, "time not announced"));
    }
    out.append("</small> <span class=\"where\">");
    if (!release.youtube.empty()) {
        out.append("<a href=\"");
        AppendUrl(out, release.youtube);
        out.append("\" rel=\"nofollow noopener\">YouTube</a> ");
    }
    if (!release.spotify.empty()) {
        out.append("<a href=\"");
        AppendUrl(out, release.spotify);
        out.append("\" rel=\"nofollow noopener\">Spotify</a> ");
    }
    out.append("<a href=\"");
    AppendUrl(out, release.source_url);
    Put(out, "\" rel=\"nofollow noopener\">", Text(lang, "Source"), "</a></span></div></li>");
}

void AppendCards(std::string& out, Lang lang, std::span<const Release> found, sys_days today, bool year) {
    out.append("<ul class=\"releases\">");
    const Release* previous = nullptr;
    for (const auto& release : found) {
        if (!previous || release.day != previous->day) {
            out.append("<li class=\"day\">");
            AppendDayName(out, lang, release.day, year);
            out.push_back(' ');
            if (release.day == today) Put(out, "<span class=\"tag\">", Text(lang, "today"), "</span>");
            out.append("</li>");
        }
        out.push_back(' ');
        AppendRelease(out, lang, release);
        previous = &release;
    }
    out.append("</ul>");
}

constexpr std::size_t kReleaseSize = 1100;

}  // namespace

std::string ReleaseCards(const Context& context, const std::vector<Release>& found, sys_days today, bool year) {
    std::string out;
    out.reserve(64 + found.size() * kReleaseSize);
    AppendCards(out, context.lang, found, today, year);
    return out;
}

std::string ReleaseList(
    const Context& context,
    const ReleaseFilter& filter,
    const std::vector<int>& years,
    const std::vector<ReleaseArtist>& artists,
    const std::vector<Release>& found,
    sys_days today
) {
    const auto lang = context.lang;
    const std::chrono::year_month_day date{today};
    const bool current_month = filter.year == static_cast<int>(date.year()) &&
                               filter.month == static_cast<int>(static_cast<unsigned>(date.month()));
    const bool filtered = !current_month || filter.artist_id != 0;
    const auto past = CountPast(found, current_month, today);
    std::string out;
    out.reserve(4096 + artists.size() * 64 + years.size() * 48 + found.size() * kReleaseSize);
    AppendFilterForm(out, lang, filter, years, artists, filtered);
    AppendMonths(out, lang, filter, filtered);
    if (found.empty()) {
        Put(out, "<p class=\"empty\">", Text(lang, "No releases found."), ' ');
        if (filter.artist_id != 0 && (filter.year != 0 || filter.month != 0)) {
            out.append("<a href=\"");
            AppendFilterPath(out, {.artist_id = filter.artist_id});
            Put(out, "\">", Text(lang, "All time"), "</a>");
        }
        out.append("</p>");
    }
    const std::span<const Release> all{found};
    if (past < all.size()) AppendCards(out, lang, all.subspan(past), today, filter.year == 0);
    if (past > 0) {
        Put(out, "<details class=\"past\"", past == all.size() ? " open" : "", "><summary>",
            Text(lang, "Earlier this month"), " <span class=\"tag\">", past, "</span></summary>");
        AppendCards(out, lang, all.first(past), today, false);
        out.append("</details> ");
    }
    if (all.size() == static_cast<std::size_t>(kReleaseLimit)) {
        Put(out, "<p class=\"note\">", Text(lang, "Not all releases are shown. Narrow the filter."), "</p>");
    }
    return out;
}

std::string ReleasesPage(const Page& page, const CalendarStatus& status, std::string_view list) {
    const auto lang = page.context.lang;
    std::string out;
    out.reserve(12 * 1024 + list.size());
    BeginLayout(out, page, page.live);
    Put(out, "<div class=\"banner\"><h1>", Text(lang, "Releases"),
        "</h1></div><main id=\"content\" class=\"releases-page\">");
    if (status.ready) {
        out.append(list);
    } else {
        Put(out, "<p class=\"empty\">", Text(lang, "Releases are still loading."), "</p>");
    }
    Put(out, "<p class=\"note\">", Text(lang, "Data and covers:"),
        " <a href=\"https://kpopofficial.com\" rel=\"nofollow noopener\">kpopofficial.com</a> ");
    if (status.finished_at) {
        Put(out, "· ", Text(lang, "updated"), ' ');
        Clock{page.context.zone}.AppendStamp(out, lang, *status.finished_at);
    }
    out.append("</p></main>");
    EndLayout(out, page);
    return out;
}

}  // namespace pabochan::view
