#pragma once

#include <chrono>
#include <string>
#include <string_view>

#include <userver/components/component_base.hpp>
#include <userver/components/component_fwd.hpp>
#include <userver/yaml_config/schema.hpp>

namespace pabochan {

// What every page needs to know about the site. It does not change while the server runs.
struct Site {
    std::string name;
    std::string base_url;  // scheme and host, without a trailing slash
    const std::chrono::time_zone* zone{};
    std::string css;
    std::string js;
    std::string icon;
};

class SiteConfig final : public userver::components::ComponentBase {
public:
    static constexpr std::string_view kName = "site-config";

    SiteConfig(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    const Site& GetSite() const { return site_; }

    static userver::yaml_config::Schema GetStaticConfigSchema();

private:
    const Site site_;
};

}  // namespace pabochan

template <>
inline constexpr bool userver::components::kHasValidate<pabochan::SiteConfig> = true;
