#include "handlers/home.hpp"

#include <chrono>
#include <optional>

#include <fmt/format.h>

#include "handlers/releases.hpp"
#include "i18n/i18n.hpp"
#include "store/releases.hpp"
#include "store/threads.hpp"

namespace pabochan {
namespace {

constexpr int kHomeThreads = 12;
constexpr int kHomeReleases = 6;

std::string RenderHome(const PageContext& page_context, std::chrono::sys_days today) {
    const auto context = page_context.MakeView();
    const auto& cluster = page_context.Sources().cluster;
    const auto& settings = page_context.Data().settings;
    const auto latest = page_context.GetFragment("home", [context, cluster, &store = page_context.Sources().store] {
        const auto data = store.Data();
        const auto cards = LoadCatalog(*cluster, data->settings, std::string{kAllBoards}, kHomeThreads);
        return Fragment{.html = view::Cards(context, cards, data->boards, true)};
    });

    FragmentPtr upcoming;
    if (settings.releases && settings.releases_home) {
        upcoming = page_context.GetFragment(
            fmt::format("releases/home/{}", today.time_since_epoch().count()),
            [context, today, cluster] {
                const auto found = LoadNextReleases(*cluster, today, kHomeReleases);
                return Fragment{
                    .html = view::ReleaseCards(context, found, today, false),
                    .pages = static_cast<int>(found.size()),
                };
            }
        );
    }

    auto page = page_context.MakePage("");
    page.description = Tr(context.lang, "Anonymous imageboard about K-pop and everything else");
    std::optional<std::string_view> upcoming_html;
    if (upcoming && upcoming->pages > 0) upcoming_html = upcoming->html;
    return view::HomePage(page, latest->html, upcoming_html);
}

}  // namespace

std::string Home::Render(const PageRequest& request) const {
    const auto today = KoreanToday();
    if (!KeepsWholePages()) return RenderHome(MakeContext(request), today);
    return ServeWhole(
        request,
        fmt::format("home/{}", today.time_since_epoch().count()),
        [today](const PageContext& context) { return RenderHome(context, today); }
    );
}

}  // namespace pabochan
