#include "web/gzip_middleware.hpp"

#include <userver/components/component.hpp>
#include <userver/http/common_headers.hpp>
#include <userver/server/http/http_response.hpp>
#include <userver/yaml_config/merge_schemas.hpp>

#include "web/gzip.hpp"

namespace pabochan {
namespace {

namespace headers = userver::http::headers;

class GzipMiddleware final : public userver::server::middlewares::HttpMiddlewareBase {
public:
    explicit GzipMiddleware(int level) : level_{level} {}

private:
    void HandleRequest(
        userver::server::http::HttpRequest& request,
        userver::server::request::RequestContext& context
    ) const override {
        Next(request, context);

        auto& response = request.GetHttpResponse();
        if (response.HasHeader(headers::kContentEncoding) || response.HasHeader(headers::kContentRange)) return;
        const auto& body = response.GetData();
        if (!ShouldGzip(request, response.GetHeader(headers::kContentType), body.size())) return;
        response.SetData(Gzip(body, level_));
        response.SetContentEncoding("gzip");
    }

    const int level_;
};

}  // namespace

GzipMiddlewareFactory::GzipMiddlewareFactory(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : HttpMiddlewareFactoryBase(config, context), level_{config["level"].As<int>(3)}
{}

std::unique_ptr<userver::server::middlewares::HttpMiddlewareBase> GzipMiddlewareFactory::Create(
    const userver::server::handlers::HttpHandlerBase&,
    userver::yaml_config::YamlConfig
) const {
    return std::make_unique<GzipMiddleware>(level_);
}

userver::yaml_config::Schema GzipMiddlewareFactory::GetStaticConfigSchema() {
    return userver::yaml_config::MergeSchemas<HttpMiddlewareFactoryBase>(R"(
type: object
description: gzip for response bodies
additionalProperties: false
properties:
    level:
        type: integer
        description: libdeflate compression level
        default: 3
        minimum: 1
        maximum: 12
)");
}

}  // namespace pabochan
