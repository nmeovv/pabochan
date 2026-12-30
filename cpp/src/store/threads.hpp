#pragma once

#include <cstdint>
#include <string>
#include <string_view>
#include <vector>

#include <userver/storages/postgres/postgres_fwd.hpp>

#include "model/model.hpp"
#include "store/settings.hpp"

namespace pabochan {

// Stands for every public board in LoadCatalog.
inline constexpr std::string_view kAllBoards = "all";

struct ThreadList {
    std::vector<Thread> threads;
    int total_pages{};
};

// These throw NotFoundError for a page or a thread that does not exist.

// Threads with the opening post and the last replies. Pages start at 1.
ThreadList LoadBoardPage(
    userver::storages::postgres::Cluster& cluster,
    const Settings& settings,
    const std::string& slug,
    std::int64_t number
);

std::vector<Card> LoadCatalog(
    userver::storages::postgres::Cluster& cluster,
    const Settings& settings,
    const std::string& slug,
    int limit
);

// The opening post and one page of replies. Page 0 holds the newest replies, the others count from the oldest.
Thread LoadThreadPage(
    userver::storages::postgres::Cluster& cluster,
    const Settings& settings,
    std::int64_t id,
    std::int64_t number,
    int size
);

}  // namespace pabochan
