#pragma once

#include <string>
#include <string_view>

#include <userver/storages/postgres/postgres_fwd.hpp>

#include "web/handler.hpp"

namespace pabochan {

// GET /healthz answers ok while the database does.
class Health final : public Handler {
public:
    static constexpr std::string_view kName = "handler-health";

    Health(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    std::string HandleRequest(
        userver::server::http::HttpRequest&,
        userver::server::request::RequestContext&
    ) const override;

private:
    const userver::storages::postgres::ClusterPtr cluster_;
};

}  // namespace pabochan
