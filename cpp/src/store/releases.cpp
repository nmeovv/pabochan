#include "store/releases.hpp"

#include <cstdint>
#include <optional>
#include <string>
#include <string_view>

#include <fmt/format.h>

#include <userver/storages/postgres/cluster.hpp>
#include <userver/storages/postgres/io/array_types.hpp>
#include <userver/storages/postgres/io/date.hpp>

#include "store/errors.hpp"
#include "store/row_reader.hpp"

namespace pabochan {
namespace {

namespace pg = userver::storages::postgres;

constexpr auto kHost = pg::ClusterHostType::kMaster;

constexpr std::string_view kShownPost =
    "EXISTS (SELECT 1 FROM release_artists a WHERE a.enabled AND a.id = ANY(p.artist_ids))";
constexpr std::string_view kOldestFirst = "day, at NULLS LAST, artist";
constexpr std::string_view kNewestFirst = "day DESC, at DESC NULLS LAST, artist";

template <typename... Args>
std::vector<Release>
ListReleases(pg::Cluster& cluster, std::string_view where, std::string_view order, int limit, const Args&... args) {
    const auto rows = cluster.Execute(
        kHost,
        fmt::format(
            "SELECT * FROM ("
            "SELECT DISTINCT ON (r.day, lower(r.title), p.artist_ids[1]) "
            "r.post_id, r.day, r.at, r.artist, r.kind, r.title, r.track, r.youtube, r.spotify, p.source_url, p.cover, "
            "p.artist_ids "
            "FROM releases r JOIN release_posts p ON p.id = r.post_id "
            "WHERE {} AND {} "
            "ORDER BY r.day, lower(r.title), p.artist_ids[1], r.position, r.at NULLS LAST, r.post_id"
            ") found ORDER BY {} LIMIT {}",
            kShownPost,
            where,
            order,
            limit
        ),
        args...
    );
    std::vector<Release> releases;
    releases.reserve(rows.Size());
    for (const auto& row : rows) {
        auto& release = releases.emplace_back();
        RowReader reader{row};
        reader.Skip() >> release.day >> release.at >> release.artist >> release.kind >> release.title >>
            release.track >> release.youtube >> release.spotify >> release.source_url >> release.cover >>
            release.artist_ids;
    }
    return releases;
}

}  // namespace

std::vector<Release> LoadReleases(pg::Cluster& cluster, const ReleaseFilter& filter) {
    std::optional<pg::Date> from;
    std::optional<pg::Date> to;
    if (filter.year != 0) {
        const std::chrono::year_month start{
            std::chrono::year{filter.year},
            std::chrono::month{filter.month != 0 ? static_cast<unsigned>(filter.month) : 1U},
        };
        const auto end = start + std::chrono::months{filter.month != 0 ? 1 : 12};
        from = pg::Date{std::chrono::sys_days{start / 1}};
        to = pg::Date{std::chrono::sys_days{end / 1}};
    }
    const std::int32_t month_only = filter.year == 0 ? filter.month : 0;
    return ListReleases(
        cluster,
        "($1::date IS NULL OR (r.day >= $1 AND r.day < $2)) "
        "AND ($3 = 0 OR extract(month FROM r.day) = $3) "
        "AND ($4 = 0 OR $4 = ANY(p.artist_ids))",
        filter.OneMonth() ? kOldestFirst : kNewestFirst,
        kReleaseLimit,
        from,
        to,
        month_only,
        filter.artist_id
    );
}

std::vector<Release> LoadNextReleases(pg::Cluster& cluster, std::chrono::sys_days from, int limit) {
    return ListReleases(cluster, "r.day >= $1", kOldestFirst, limit, pg::Date{from});
}

std::vector<int> LoadReleaseYears(pg::Cluster& cluster) {
    return cluster
        .Execute(
            kHost,
            fmt::format(
                "SELECT DISTINCT extract(year FROM r.day)::int AS year "
                "FROM releases r JOIN release_posts p ON p.id = r.post_id WHERE {} ORDER BY year DESC",
                kShownPost
            )
        )
        .AsContainer<std::vector<int>>();
}

std::vector<ReleaseArtist> LoadReleaseArtists(pg::Cluster& cluster) {
    const auto rows = cluster.Execute(
        kHost,
        "SELECT a.id, a.name, a.enabled, count(*) AS posts "
        "FROM release_artists a JOIN release_posts p ON a.id = ANY(p.artist_ids) "
        "GROUP BY a.id ORDER BY lower(a.name), a.id"
    );
    std::vector<ReleaseArtist> artists;
    for (const auto& row : rows) {
        ReleaseArtist artist;
        bool enabled{};
        RowReader{row} >> artist.id >> artist.name >> enabled;
        if (enabled) artists.push_back(std::move(artist));
    }
    return artists;
}

CalendarStatus LoadCalendarStatus(pg::Cluster& cluster) {
    const auto rows = cluster.Execute(
        kHost, "SELECT EXISTS (SELECT FROM release_posts) AS ready, finished_at FROM release_checks"
    );
    if (rows.IsEmpty()) throw NotFoundError{};
    CalendarStatus status;
    RowReader{rows.Front()} >> status.ready >> status.finished_at;
    return status;
}

}  // namespace pabochan
