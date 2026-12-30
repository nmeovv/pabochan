#include "handlers/health.hpp"

#include <chrono>

#include <userver/components/component.hpp>
#include <userver/http/common_headers.hpp>
#include <userver/server/http/http_response.hpp>
#include <userver/storages/postgres/cluster.hpp>
#include <userver/storages/postgres/component.hpp>

#include "store/site_store.hpp"
#include "web/responses.hpp"

namespace pabochan {
namespace {

// Shorter than the default, so that a lost database shows at once.
constexpr userver::storages::postgres::CommandControl kLimits{std::chrono::seconds{2}, std::chrono::seconds{2}};

}  // namespace

Health::Health(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : Handler(config, context),
      cluster_{context.FindComponent<userver::components::Postgres>(kDatabaseComponent).GetCluster()}
{}

std::string Health::HandleRequest(
    userver::server::http::HttpRequest& request,
    userver::server::request::RequestContext&
) const {
    cluster_->Execute(userver::storages::postgres::ClusterHostType::kMaster, kLimits, "SELECT 1");
    request.GetHttpResponse().SetHeader(userver::http::headers::kContentType, std::string{kPlainText});
    return "ok";
}

}  // namespace pabochan
