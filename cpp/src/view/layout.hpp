#pragma once

#include <string>
#include <string_view>

#include "view/view.hpp"

namespace pabochan::view {

// Everything before and after the content of a page. `live` preloads the script of live updates.
void BeginLayout(std::string& out, const Page& page, bool live);
void EndLayout(std::string& out, const Page& page);

// The label must be escaped already.
void AppendTelegramIcon(std::string& out, std::string_view label);

}  // namespace pabochan::view
