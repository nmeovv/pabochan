#include "config/site.hpp"

#include <algorithm>
#include <stdexcept>

#include <userver/components/component.hpp>
#include <userver/yaml_config/merge_schemas.hpp>

#include "assets/assets.hpp"

namespace pabochan {
namespace {

std::string Origin(const std::string& url) {
    const auto scheme_end = url.find("://");
    const auto scheme = url.substr(0, scheme_end);
    if (scheme_end == std::string::npos || (scheme != "http" && scheme != "https")) {
        throw std::runtime_error("base-url must be a full http or https url");
    }
    const auto host = scheme_end + 3;
    const auto host_end = std::min(url.find_first_of("/?#", host), url.size());
    if (host_end == host) throw std::runtime_error("base-url has no host");
    return url.substr(0, host_end);
}

}  // namespace

SiteConfig::SiteConfig(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : ComponentBase(config, context),
      site_{
          .name = config["name"].As<std::string>(),
          .base_url = Origin(config["base-url"].As<std::string>()),
          .zone = std::chrono::locate_zone(config["timezone"].As<std::string>()),  // throws on an unknown name
          .css = AssetUrl("app.css"),
          .js = ScriptUrl(),
          .icon = AssetUrl("icon.svg"),
      }
{}

userver::yaml_config::Schema SiteConfig::GetStaticConfigSchema() {
    return userver::yaml_config::MergeSchemas<ComponentBase>(R"(
type: object
description: name, address and time zone of the site
additionalProperties: false
properties:
    name:
        type: string
        description: site name
    base-url:
        type: string
        description: public address of the site
    timezone:
        type: string
        description: IANA time zone of the dates on pages
)");
}

}  // namespace pabochan
