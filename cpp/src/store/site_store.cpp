#include "store/site_store.hpp"

#include <chrono>
#include <exception>
#include <optional>

#include <userver/components/component.hpp>
#include <userver/engine/sleep.hpp>
#include <userver/engine/task/cancel.hpp>
#include <userver/logging/log.hpp>
#include <userver/storages/postgres/cluster.hpp>
#include <userver/storages/postgres/component.hpp>
#include <userver/storages/postgres/exceptions.hpp>
#include <userver/storages/postgres/notify.hpp>
#include <userver/utils/async.hpp>

namespace pabochan {
namespace {

namespace pg = userver::storages::postgres;
namespace engine = userver::engine;

constexpr std::string_view kChannel = "pabochan_changed";
constexpr std::chrono::seconds kRetryDelay{1};

}  // namespace

SiteStore::SiteStore(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : ComponentBase(config, context),
      cluster_{context.FindComponent<userver::components::Postgres>(kDatabaseComponent).GetCluster()}
{
    Reload();
    listener_ = userver::utils::CriticalAsyncBackground(
        "site-store-listener",
        engine::current_task::GetTaskProcessor(),
        [this] { ListenForever(); }
    );
}

void SiteStore::Reload() {
    data_.Assign({.settings = LoadSettings(*cluster_), .boards = LoadBoards(*cluster_)});
    ++changes_;
}

void SiteStore::ListenForever() {
    while (!engine::current_task::ShouldCancel()) {
        try {
            ListenOnce();
        } catch (const std::exception& error) {
            if (engine::current_task::ShouldCancel()) return;
            LOG_WARNING() << "lost the notifications of the database, trying again: " << error;
            engine::InterruptibleSleepFor(kRetryDelay);
        }
    }
}

void SiteStore::ListenOnce() {
    std::optional<pg::NotifyScope> scope{cluster_->Listen(kChannel)};
    // Notifications sent while nobody listened are lost, so catch up.
    Reload();
    try {
        while (true) {
            scope->WaitNotify({});
            Reload();
        }
    } catch (const pg::ConnectionTimeoutError&) {
        // Without a deadline this is a cancelled wait. UNLISTEN needs a task that may still wait.
        if (!engine::current_task::ShouldCancel()) throw;
        const engine::TaskCancellationBlocker blocker;
        scope.reset();
    }
}

}  // namespace pabochan
