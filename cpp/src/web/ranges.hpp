#pragma once

#include <cstddef>
#include <string_view>

namespace pabochan {

struct ByteRange {
    enum class Kind { kWhole, kPart, kInvalid, kOutside };

    Kind kind{Kind::kWhole};
    std::size_t start{0};
    std::size_t length{0};
};

// Several ranges in one header give kWhole, which RFC 9110 allows.
ByteRange ParseRange(std::string_view header, std::size_t size);

// Weak comparison of an If-None-Match list with the tag of a file. The tag may be empty.
bool MatchesETag(std::string_view if_none_match, std::string_view etag);

}  // namespace pabochan
