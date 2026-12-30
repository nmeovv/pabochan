#pragma once

#include <string>

#include "forms/form_tokens.hpp"
#include "web/page_cache.hpp"

namespace pabochan {

// Stand for the values of one visitor while a page for the cache is rendered.
// They are random for every build and never sent out, so no text of a post can contain them.
struct FormMarkers {
    FormMarkers();

    std::string prefix;
    std::string stamp;
    std::string captcha_id;
};

// Cuts the markers out of the page and remembers their places.
Fragment SplitPage(const std::string& html, const FormMarkers& markers);

// The page for one visitor, with a new stamp and a new captcha.
std::string FillPage(const Fragment& page, FormTokens& tokens);

}  // namespace pabochan
