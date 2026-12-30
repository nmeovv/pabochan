#pragma once

// Ports of the templates in internal/web/view. Pure functions: no userver, no I/O, no clock.

#include <chrono>
#include <cstdint>
#include <optional>
#include <string>
#include <string_view>
#include <vector>

#include "model/model.hpp"

namespace pabochan::view {

// What the shared parts of pages depend on besides their data.
struct Context {
    Lang lang{};
    const std::chrono::time_zone* zone{};
    std::string_view origin;  // for picture search links, as WithOrigin
};

// The frame around the content, as Page in view.go. Staff does not exist in this version.
struct Page {
    Context context;
    Theme theme{};
    std::string_view site_name;
    std::string_view css;
    std::string_view js;
    std::string_view icon;
    std::string title;
    std::string description;
    std::string image;  // path of the preview picture, or empty
    std::string accent;
    std::string current;  // slug of the board, "releases" or empty
    const std::vector<Board>* boards{};  // all boards; the frame hides the staff ones
    std::int64_t thread_id{};
    bool players{};
    bool youtube_nocookie{};
    bool search{};
    bool chat_feed{};
    bool releases{};
    bool live{};
    bool reactions{};
    bool rooms{};
    bool framed{};
};

struct Form {
    Board board;
    std::int64_t thread_id{};
    std::string body;
    bool names{};
    bool icons{};
    bool stickers{};
    bool files{};
    bool audio_video{};
    bool url_uploads{};
    bool polls{};
    int max_file_mb{};
    std::string captcha_id;  // empty when no captcha is needed
    std::string stamp;
};

struct Pager {
    int number{};  // 0 is the page with the newest replies
    int total{};
};

// Shared parts: the same for every visitor with the same language, so they can be cached.
std::string Cards(const Context&, const std::vector<Card>&, const std::vector<Board>&, bool show_board);
std::string Previews(const Context&, const std::vector<Thread>&);
std::string Posts(const Context&, const Thread&, int number, int size);
std::string ReleaseCards(const Context&, const std::vector<Release>&, std::chrono::sys_days today, bool year);
std::string ReleaseList(
    const Context&,
    const ReleaseFilter&,
    const std::vector<int>& years,
    const std::vector<ReleaseArtist>&,
    const std::vector<Release>&,
    std::chrono::sys_days today
);

// Whole pages around the shared parts.
std::string HomePage(const Page&, std::string_view latest, const std::optional<std::string_view>& upcoming);
std::string BoardPage(const Page&, const Board&, int number, int total, std::string_view threads, const Form*);
std::string ThreadPage(
    const Page&,
    const Board&,
    const Thread&,  // its posts are not used
    const Pager&,
    std::string_view posts,
    const Form*,
    bool live
);
std::string ReleasesPage(const Page&, const CalendarStatus&, std::string_view list);
std::string MessagePage(const Page&, std::string_view heading, std::string_view text);

// "Subject · /b/"
std::string PageTitle(const Thread&);

}  // namespace pabochan::view
