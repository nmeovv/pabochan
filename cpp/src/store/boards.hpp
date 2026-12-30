#pragma once

#include <vector>

#include <userver/storages/postgres/postgres_fwd.hpp>

#include "model/model.hpp"

namespace pabochan {

// All boards except the rooms, in the order of the menu.
std::vector<Board> LoadBoards(userver::storages::postgres::Cluster& cluster);

}  // namespace pabochan
