#include "handlers/releases.hpp"

#include <algorithm>

#include <fmt/format.h>

#include "i18n/i18n.hpp"
#include "store/errors.hpp"
#include "store/releases.hpp"
#include "web/responses.hpp"

namespace pabochan {
namespace {

using userver::server::http::HttpRequest;

std::int64_t ReadChoice(const HttpRequest& http, std::string_view name, std::int64_t low, std::int64_t high) {
    const auto& text = http.GetArg(name);
    if (text.empty()) return 0;
    const auto number = ParseInt(text);
    if (!number || *number < low || *number > high) throw NotFoundError{};
    return *number;
}

// An address without a filter means the current month.
ReleaseFilter ReadFilter(const HttpRequest& http, std::chrono::sys_days today) {
    // Search is not supported yet.
    if (http.GetArg("q").find_first_not_of(" \t\r\n") != std::string::npos) throw NotFoundError{};
    if (!http.HasArg("year") && !http.HasArg("month") && !http.HasArg("artist")) {
        const std::chrono::year_month_day date{today};
        return {.year = static_cast<int>(date.year()), .month = static_cast<int>(static_cast<unsigned>(date.month()))};
    }
    return {
        .year = static_cast<int>(ReadChoice(http, "year", 1990, 2100)),
        .month = static_cast<int>(ReadChoice(http, "month", 1, 12)),
        .artist_id = ReadChoice(http, "artist", 1, std::int64_t{1} << 53),
    };
}

void RequireCalendar(const SiteData& site) {
    if (!site.settings.releases) throw NotFoundError{};
}

std::string RenderReleases(const PageContext& context, const ReleaseFilter& filter, std::chrono::sys_days today) {
    const auto list = context.GetFragment(
        fmt::format(
            "releases/{}/{}/{}/{}", filter.year, filter.month, filter.artist_id, today.time_since_epoch().count()
        ),
        [view = context.MakeView(), filter, today, cluster = context.Sources().cluster] {
            const auto artists = LoadReleaseArtists(*cluster);
            if (filter.artist_id != 0 &&
                std::ranges::find(artists, filter.artist_id, &ReleaseArtist::id) == artists.end()) {
                throw NotFoundError{};
            }
            const auto years = LoadReleaseYears(*cluster);
            const auto found = LoadReleases(*cluster, filter);
            return Fragment{.html = view::ReleaseList(view, filter, years, artists, found, today)};
        }
    );
    // Not a cached part: a check of the calendar that found nothing new still moves its time. Whole pages do keep it.
    const auto status = LoadCalendarStatus(*context.Sources().cluster);

    const auto lang = context.GetLang();
    auto page = context.MakePage(std::string{Tr(lang, "Releases")});
    page.description = Tr(lang, "K-pop releases by date: albums, singles and pre-releases.");
    page.current = "releases";
    return view::ReleasesPage(page, status, list->html);
}

}  // namespace

std::chrono::sys_days KoreanToday() {
    return std::chrono::floor<std::chrono::days>(std::chrono::system_clock::now() + std::chrono::hours{9});
}

std::string Releases::Render(const PageRequest& request) const {
    RequireCalendar(request.site);
    const auto today = KoreanToday();
    const auto filter = ReadFilter(request.http, today);
    if (!KeepsWholePages()) return RenderReleases(MakeContext(request), filter, today);
    return ServeWhole(
        request,
        fmt::format(
            "releases/{}/{}/{}/{}", filter.year, filter.month, filter.artist_id, today.time_since_epoch().count()
        ),
        [filter, today](const PageContext& context) { return RenderReleases(context, filter, today); }
    );
}

std::string ReleasesSlash::Render(const PageRequest& request) const {
    RequireCalendar(request.site);
    return Redirect(request.http, userver::server::http::HttpStatus::kFound, "/releases/");
}

}  // namespace pabochan
