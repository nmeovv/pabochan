#include "store/settings.hpp"

#include <userver/formats/json/value.hpp>
#include <userver/storages/postgres/cluster.hpp>
#include <userver/storages/postgres/io/json_types.hpp>

namespace pabochan {
namespace {

template <typename T>
void Read(const userver::formats::json::Value& data, const char* key, T& field) {
    field = data[key].As<T>(field);
}

}  // namespace

Settings LoadSettings(userver::storages::postgres::Cluster& cluster) {
    namespace pg = userver::storages::postgres;

    Settings settings;
    const auto data = cluster.Execute(pg::ClusterHostType::kMaster, "SELECT data FROM settings")
                          .AsOptionalSingleRow<userver::formats::json::Value>();
    if (!data) return settings;

    Read(*data, "players", settings.players);
    Read(*data, "youtube_nocookie", settings.youtube_nocookie);
    Read(*data, "search", settings.search);
    Read(*data, "chat_feed", settings.chat_feed);
    Read(*data, "rooms", settings.rooms);
    Read(*data, "releases", settings.releases);
    Read(*data, "releases_home", settings.releases_home);
    Read(*data, "reactions", settings.reactions);
    Read(*data, "polls", settings.polls);
    Read(*data, "mask_mentions", settings.mask_mentions);
    Read(*data, "live", settings.live);
    Read(*data, "thread_tail", settings.thread_tail);
    Read(*data, "posting", settings.posting);
    Read(*data, "names", settings.names);
    Read(*data, "icons", settings.icons);
    Read(*data, "stickers", settings.stickers);
    Read(*data, "sticker_pack", settings.sticker_pack);
    Read(*data, "uploads", settings.uploads);
    Read(*data, "url_uploads", settings.url_uploads);
    Read(*data, "audio_video", settings.audio_video);
    Read(*data, "max_file_mb", settings.max_file_mb);
    Read(*data, "captcha", settings.captcha);
    Read(*data, "adaptive_captcha", settings.adaptive_captcha);
    return settings;
}

}  // namespace pabochan
