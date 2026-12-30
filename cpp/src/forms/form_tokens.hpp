#pragma once

#include <string>
#include <string_view>

#include <userver/components/component_base.hpp>
#include <userver/components/component_fwd.hpp>
#include <userver/yaml_config/schema.hpp>

#include "forms/captcha_store.hpp"

namespace pabochan {

// The parts of a posting form that differ for every visitor.
class FormTokens final : public userver::components::ComponentBase {
public:
    static constexpr std::string_view kName = "form-tokens";

    FormTokens(const userver::components::ComponentConfig&, const userver::components::ComponentContext&);

    // The current time, signed as Hasher.Stamp does it.
    std::string Stamp() const;

    std::string IssueCaptcha() { return captchas_.Issue(); }

    static userver::yaml_config::Schema GetStaticConfigSchema();

private:
    const std::string secret_;
    CaptchaStore captchas_;
};

}  // namespace pabochan

template <>
inline constexpr bool userver::components::kHasValidate<pabochan::FormTokens> = true;
