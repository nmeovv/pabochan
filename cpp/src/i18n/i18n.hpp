#pragma once

#include <cstdint>
#include <string>
#include <string_view>

#include "model/model.hpp"

namespace pabochan {

// Port of tr in internal/web/view/i18n.go: English is the key, an unknown text comes back unchanged.
std::string_view Tr(Lang lang, std::string_view english);

// Port of plural: "3 replies" for (3, "reply").
std::string Plural(Lang lang, std::int64_t count, std::string_view one);

}  // namespace pabochan
