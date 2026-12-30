#include "forms/form_tokens.hpp"

#include <chrono>

#include <fmt/format.h>

#include <userver/components/component.hpp>
#include <userver/crypto/base64.hpp>
#include <userver/crypto/hash.hpp>
#include <userver/yaml_config/merge_schemas.hpp>

namespace pabochan {

FormTokens::FormTokens(
    const userver::components::ComponentConfig& config,
    const userver::components::ComponentContext& context
)
    : ComponentBase(config, context), secret_{config["secret"].As<std::string>()}
{}

std::string FormTokens::Stamp() const {
    namespace crypto = userver::crypto;
    const auto now = std::chrono::system_clock::now().time_since_epoch();
    const auto ms = fmt::to_string(std::chrono::duration_cast<std::chrono::milliseconds>(now).count());
    const auto sum = crypto::hash::HmacSha256(secret_, "stamp:" + ms, crypto::hash::OutputEncoding::kBinary);
    return ms + "." + crypto::base64::Base64UrlEncode(sum, crypto::base64::Pad::kWithout);
}

userver::yaml_config::Schema FormTokens::GetStaticConfigSchema() {
    return userver::yaml_config::MergeSchemas<ComponentBase>(R"(
type: object
description: stamps and captchas of posting forms
additionalProperties: false
properties:
    secret:
        type: string
        description: key of the form stamps
)");
}

}  // namespace pabochan
