#include <algorithm>
#include <cstdlib>
#include <string>
#include <thread>

#include <userver/components/minimal_server_component_list.hpp>
#include <userver/storages/postgres/component.hpp>
#include <userver/testsuite/testsuite_support.hpp>
#include <userver/utils/daemon_run.hpp>

#include "config/site.hpp"
#include "forms/form_tokens.hpp"
#include "handlers/boards.hpp"
#include "handlers/favicon.hpp"
#include "handlers/health.hpp"
#include "handlers/home.hpp"
#include "handlers/not_found.hpp"
#include "handlers/releases.hpp"
#include "handlers/robots.hpp"
#include "handlers/static_files.hpp"
#include "handlers/threads.hpp"
#include "store/site_store.hpp"
#include "web/common_headers.hpp"
#include "web/gzip_middleware.hpp"
#include "web/page_cache.hpp"

int main(int argc, char* argv[]) {
    // The static config cannot count cores by itself. An existing value wins.
    setenv("WORKER_THREADS", std::to_string(std::max(1U, std::thread::hardware_concurrency())).c_str(), 0);

    const auto components =
        userver::components::MinimalServerComponentList()
            .Append<userver::components::TestsuiteSupport>()  // components::Postgres looks it up
            .Append<userver::components::Postgres>(pabochan::kDatabaseComponent)
            .Append<pabochan::CommonHeadersFactory>()
            .Append<pabochan::GzipMiddlewareFactory>()
            .Append<pabochan::SiteConfig>()
            .Append<pabochan::SiteStore>()
            .Append<pabochan::PageCache>()
            .Append<pabochan::FormTokens>()
            .Append<pabochan::Home>()
            .Append<pabochan::BoardPage>()
            .Append<pabochan::BoardSlash>()
            .Append<pabochan::ThreadPage>()
            .Append<pabochan::Releases>()
            .Append<pabochan::ReleasesSlash>()
            .Append<pabochan::StaticFiles>()
            .Append<pabochan::StaticFiles>(pabochan::StaticFiles::kVersionedName)
            .Append<pabochan::StaticIcons>()
            .Append<pabochan::Robots>()
            .Append<pabochan::Favicon>()
            .Append<pabochan::Health>()
            .Append<pabochan::NotFound>();
    return userver::utils::DaemonMain(argc, argv, components);
}
