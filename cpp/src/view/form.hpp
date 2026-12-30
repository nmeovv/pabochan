#pragma once

#include <string>

#include "view/view.hpp"

namespace pabochan::view {

void AppendPostForm(std::string& out, Lang lang, const Form& form);

}  // namespace pabochan::view
