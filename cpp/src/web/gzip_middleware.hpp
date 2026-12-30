#pragma once

#include <memory>
#include <string_view>

#include <userver/server/middlewares/http_middleware_base.hpp>

namespace pabochan {

// Compresses the finished body of any handler. Nothing compressed is kept.
class GzipMiddlewareFactory final : public userver::server::middlewares::HttpMiddlewareFactoryBase {
public:
    static constexpr std::string_view kName = "gzip";

    GzipMiddlewareFactory(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    static userver::yaml_config::Schema GetStaticConfigSchema();

private:
    std::unique_ptr<userver::server::middlewares::HttpMiddlewareBase> Create(
        const userver::server::handlers::HttpHandlerBase&,
        userver::yaml_config::YamlConfig
    ) const override;

    const int level_;
};

}  // namespace pabochan

template <>
inline constexpr bool userver::components::kHasValidate<pabochan::GzipMiddlewareFactory> = true;
