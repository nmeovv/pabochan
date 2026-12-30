#pragma once

#include <cstddef>
#include <cstdint>
#include <functional>
#include <memory>
#include <mutex>
#include <stdexcept>
#include <string>
#include <string_view>
#include <unordered_map>
#include <vector>

#include <userver/components/component_base.hpp>
#include <userver/components/component_fwd.hpp>
#include <userver/concurrent/background_task_storage.hpp>
#include <userver/engine/semaphore.hpp>
#include <userver/yaml_config/schema.hpp>

#include "model/model.hpp"
#include "store/site_store.hpp"

namespace pabochan {

// A place in a whole page where a value of one visitor goes.
struct FormSlot {
    enum class Kind { kStamp, kCaptchaId };

    std::size_t offset{};
    Kind kind{};
};

// The part of a page that is the same for every visitor with the same language, or a whole page.
struct Fragment {
    std::string html;
    Thread thread{};  // without posts
    std::string description{};
    std::string image{};
    int pages{};

    // Only whole pages have these.
    bool is_whole{};
    std::vector<FormSlot> slots{};
};

using FragmentPtr = std::shared_ptr<const Fragment>;

// Too many pages are being built already.
struct BusyError final : std::runtime_error {
    BusyError() : std::runtime_error("too much work is waiting") {}
};

// Keeps fragments until SiteStore::Changes moves. Readers of a busy page share one build.
class PageCache final : public userver::components::ComponentBase {
public:
    static constexpr std::string_view kName = "page-cache";

    // Runs in its own task, so it must own everything it uses, apart from components older than the cache.
    using Build = std::function<Fragment()>;

    PageCache(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    // Whether handlers should keep finished pages and not only the shared parts.
    bool KeepsWholePages() const { return keeps_whole_pages_; }

    // Throws BusyError or whatever the build throws. Errors are not kept.
    FragmentPtr Get(const std::string& key, Build build);

    static userver::yaml_config::Schema GetStaticConfigSchema();

private:
    struct Loading;
    using LoadingPtr = std::shared_ptr<Loading>;

    void Start(const std::string& key, std::uint64_t version, LoadingPtr loading, Build build);
    FragmentPtr Run(const Build& build);
    void Finish(const std::string& key, std::uint64_t version, const LoadingPtr& loading);

    const SiteStore& store_;
    const bool keeps_whole_pages_;
    userver::engine::Semaphore builds_;

    std::mutex mutex_;  // never held across a context switch
    std::uint64_t version_{0};
    std::size_t size_{0};
    std::unordered_map<std::string, FragmentPtr> fragments_;
    std::unordered_map<std::string, LoadingPtr> loading_;

    userver::concurrent::BackgroundTaskStorage tasks_;  // last, so the builds stop before the rest goes away
};

}  // namespace pabochan

template <>
inline constexpr bool userver::components::kHasValidate<pabochan::PageCache> = true;
