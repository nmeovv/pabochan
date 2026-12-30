#pragma once

#include <string>
#include <string_view>

#include "view/view.hpp"

namespace pabochan::view {

// "sticky", "archived" and the like after a subject.
void AppendThreadTags(std::string& out, Lang lang, const Thread& thread);

// The path and the text must be escaped already.
void AppendPageLink(std::string& out, std::string_view path, std::string_view text, bool current);

}  // namespace pabochan::view
