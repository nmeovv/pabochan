#include "web/page_cache.hpp"

#include <chrono>
#include <exception>
#include <utility>

#include <userver/components/component.hpp>
#include <userver/engine/deadline.hpp>
#include <userver/engine/multi_consumer_event.hpp>
#include <userver/engine/task/cancel.hpp>
#include <userver/yaml_config/merge_schemas.hpp>

#include "config/site.hpp"

namespace pabochan {
namespace {

namespace engine = userver::engine;

constexpr std::size_t kMaxCachedHtml = 64 << 20;
constexpr std::size_t kParallelBuilds = 8;
constexpr std::chrono::seconds kBuildQueue{2};
constexpr std::chrono::seconds kBuildTimeout{10};

std::size_t StoredSize(const std::string& key, const Fragment& fragment) {
    // Only the HTML counts for parts, as in Go.
    if (!fragment.is_whole) return fragment.html.capacity();
    return sizeof(Fragment) + key.capacity() + fragment.html.capacity() + fragment.slots.capacity() * sizeof(FormSlot);
}

}  // namespace

struct PageCache::Loading {
    engine::MultiConsumerEvent done;
    FragmentPtr fragment;  // this and the error are written before `done` and only read after it
    std::exception_ptr error;
};

PageCache::PageCache(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : ComponentBase(config, context),
      store_{context.FindComponent<SiteStore>()},
      keeps_whole_pages_{config["mode"].As<std::string>("parts") == "whole"},  // the schema allows nothing else
      builds_{kParallelBuilds}
{
    // Builds use the site too, so it must stop after the cache.
    context.FindComponent<SiteConfig>();
}

FragmentPtr PageCache::Get(const std::string& key, Build build) {
    const auto now = store_.Changes();
    decltype(fragments_) old_fragments;  // freed without the lock
    LoadingPtr loading;
    bool is_first = false;
    {
        const std::lock_guard lock{mutex_};
        if (now > version_) {
            // Readers of the new version must not join a build that started before the change.
            version_ = now;
            size_ = 0;
            old_fragments.swap(fragments_);
            loading_.clear();
        }
        if (now == version_) {
            if (const auto found = fragments_.find(key); found != fragments_.end()) return found->second;
            auto& shared = loading_[key];
            is_first = !shared;
            if (is_first) shared = std::make_shared<Loading>();
            loading = shared;
        } else {
            // This reader saw the version just before the change, so its result is of no use to others.
            is_first = true;
            loading = std::make_shared<Loading>();
        }
    }
    if (is_first) Start(key, now, loading, std::move(build));

    if (loading->done.WaitUntil({}) != engine::FutureStatus::kReady) {
        throw std::runtime_error("the reader left before the page was ready");
    }
    if (loading->error) std::rethrow_exception(loading->error);
    return loading->fragment;
}

void PageCache::Start(const std::string& key, std::uint64_t version, LoadingPtr loading, Build build) {
    // A critical task always starts, so the readers always get an answer.
    tasks_.CriticalAsyncDetach("build-page", [this, key, version, loading = std::move(loading), build = std::move(build)] {
        try {
            loading->fragment = Run(build);
        } catch (const std::exception&) {
            loading->error = std::current_exception();
        }
        Finish(key, version, loading);
        loading->done.Send();
    });
}

FragmentPtr PageCache::Run(const Build& build) {
    engine::current_task::SetDeadline(engine::Deadline::FromDuration(kBuildTimeout));
    if (!builds_.try_lock_shared_for(kBuildQueue)) throw BusyError{};
    const engine::SemaphoreLock lock{builds_, std::adopt_lock};
    return std::make_shared<const Fragment>(build());
}

void PageCache::Finish(const std::string& key, std::uint64_t version, const LoadingPtr& loading) {
    decltype(fragments_) dropped;  // freed without the lock
    const std::lock_guard lock{mutex_};
    if (version_ != version) return;
    if (const auto found = loading_.find(key); found != loading_.end() && found->second == loading) {
        loading_.erase(found);
    }
    if (!loading->fragment) return;
    const auto size = StoredSize(key, *loading->fragment);
    if (size > kMaxCachedHtml) return;
    if (size_ + size > kMaxCachedHtml) {
        dropped.swap(fragments_);
        size_ = 0;
    }
    fragments_.insert_or_assign(key, loading->fragment);
    size_ += size;
}

userver::yaml_config::Schema PageCache::GetStaticConfigSchema() {
    return userver::yaml_config::MergeSchemas<ComponentBase>(R"(
type: object
description: cache of rendered HTML
additionalProperties: false
properties:
    mode:
        type: string
        description: keep the shared parts of pages, or whole pages without the values of one visitor
        default: parts
        enum:
          - parts
          - whole
)");
}

}  // namespace pabochan
