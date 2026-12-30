#pragma once

#include <atomic>
#include <cstdint>
#include <string>
#include <string_view>
#include <vector>

#include <userver/components/component_base.hpp>
#include <userver/components/component_fwd.hpp>
#include <userver/engine/task/task_with_result.hpp>
#include <userver/rcu/rcu.hpp>
#include <userver/storages/postgres/postgres_fwd.hpp>

#include "store/boards.hpp"
#include "store/settings.hpp"

namespace pabochan {

inline const std::string kDatabaseComponent = "postgres";

struct SiteData {
    Settings settings;
    std::vector<Board> boards;
};

// Settings and boards in memory. NOTIFY pabochan_changed reloads them and moves the data version.
class SiteStore final : public userver::components::ComponentBase {
public:
    static constexpr std::string_view kName = "site-store";

    SiteStore(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    userver::rcu::ReadablePtr<SiteData> Data() const { return data_.Read(); }

    // Grows after every announced change of the database. A page cache must read it before the data of the page.
    std::uint64_t Changes() const noexcept { return changes_.load(); }

private:
    void Reload();
    void ListenForever();
    void ListenOnce();

    const userver::storages::postgres::ClusterPtr cluster_;
    userver::rcu::Variable<SiteData> data_;
    std::atomic<std::uint64_t> changes_{0};
    userver::engine::TaskWithResult<void> listener_;  // last, so it stops before the data goes away
};

}  // namespace pabochan
