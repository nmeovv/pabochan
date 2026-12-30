#pragma once

#include <string>

#include <userver/storages/postgres/postgres_fwd.hpp>

namespace pabochan {

// The switches that change read-only pages. The initial values are DefaultSettings of the Go version.
struct Settings {
    // Any page
    bool players{true};
    bool youtube_nocookie{false};
    bool search{true};
    bool chat_feed{true};
    bool rooms{false};
    bool releases{false};
    bool releases_home{true};

    // Posts and threads
    bool reactions{true};
    bool polls{false};
    bool mask_mentions{true};
    bool live{true};
    int thread_tail{100};

    // The posting form
    bool posting{true};
    bool names{true};
    bool icons{true};
    bool stickers{true};
    std::string sticker_pack{"pawsoff"};
    bool uploads{true};
    bool url_uploads{false};
    bool audio_video{true};
    int max_file_mb{40};
    bool captcha{true};
    bool adaptive_captcha{true};

    bool Adaptive() const { return captcha && adaptive_captcha; }
};

// Saved values over the defaults, so a missing key keeps its default.
Settings LoadSettings(userver::storages::postgres::Cluster& cluster);

}  // namespace pabochan
