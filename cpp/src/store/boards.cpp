#include "store/boards.hpp"

#include <userver/storages/postgres/cluster.hpp>

namespace pabochan {

std::vector<Board> LoadBoards(userver::storages::postgres::Cluster& cluster) {
    namespace pg = userver::storages::postgres;
    return cluster
        .Execute(
            pg::ClusterHostType::kMaster,
            "SELECT slug, title, description, accent, max_files, nsfw, read_only, staff_only "
            "FROM boards WHERE slug <> 'rooms' ORDER BY position, slug"
        )
        .AsContainer<std::vector<Board>>(pg::kRowTag);
}

}  // namespace pabochan
