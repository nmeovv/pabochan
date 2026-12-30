#pragma once

#include <chrono>
#include <vector>

#include <userver/storages/postgres/postgres_fwd.hpp>

#include "model/model.hpp"

namespace pabochan {

std::vector<Release> LoadReleases(userver::storages::postgres::Cluster& cluster, const ReleaseFilter& filter);

std::vector<Release>
LoadNextReleases(userver::storages::postgres::Cluster& cluster, std::chrono::sys_days from, int limit);

// Newest first.
std::vector<int> LoadReleaseYears(userver::storages::postgres::Cluster& cluster);

// Only the artists that staff left enabled.
std::vector<ReleaseArtist> LoadReleaseArtists(userver::storages::postgres::Cluster& cluster);

CalendarStatus LoadCalendarStatus(userver::storages::postgres::Cluster& cluster);

}  // namespace pabochan
