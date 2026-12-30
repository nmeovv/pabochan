#include "web/ranges.hpp"

#include <algorithm>
#include <charconv>
#include <optional>

namespace pabochan {
namespace {

std::string_view Trim(std::string_view text) {
    const auto begin = text.find_first_not_of(" \t");
    if (begin == std::string_view::npos) return {};
    return text.substr(begin, text.find_last_not_of(" \t") - begin + 1);
}

std::optional<std::size_t> ParseNumber(std::string_view text) {
    std::size_t value{};
    const auto* end = text.data() + text.size();
    const auto [stop, error] = std::from_chars(text.data(), end, value);
    if (text.empty() || error != std::errc{} || stop != end) return std::nullopt;
    return value;
}

}  // namespace

ByteRange ParseRange(std::string_view header, std::size_t size) {
    using Kind = ByteRange::Kind;
    constexpr std::string_view kUnit = "bytes=";

    if (header.empty()) return {};
    if (!header.starts_with(kUnit)) return {.kind = Kind::kInvalid};
    header.remove_prefix(kUnit.size());
    if (header.find(',') != std::string_view::npos) return {};

    const auto dash = header.find('-');
    if (dash == std::string_view::npos) return {.kind = Kind::kInvalid};
    const auto first = Trim(header.substr(0, dash));
    const auto last = Trim(header.substr(dash + 1));

    if (first.empty()) {
        const auto suffix = ParseNumber(last);
        if (!suffix) return {.kind = Kind::kInvalid};
        const auto length = std::min(*suffix, size);
        return {.kind = Kind::kPart, .start = size - length, .length = length};
    }

    const auto start = ParseNumber(first);
    if (!start) return {.kind = Kind::kInvalid};
    if (*start >= size) return {.kind = Kind::kOutside};
    if (last.empty()) return {.kind = Kind::kPart, .start = *start, .length = size - *start};
    const auto end = ParseNumber(last);
    if (!end || *end < *start) return {.kind = Kind::kInvalid};
    return {.kind = Kind::kPart, .start = *start, .length = std::min(*end, size - 1) - *start + 1};
}

bool MatchesETag(std::string_view if_none_match, std::string_view etag) {
    while (!if_none_match.empty()) {
        const auto end = std::min(if_none_match.find(','), if_none_match.size());
        auto tag = Trim(if_none_match.substr(0, end));
        if (tag == "*") return true;
        if (tag.starts_with("W/")) tag.remove_prefix(2);
        if (!etag.empty() && tag == etag) return true;
        if_none_match.remove_prefix(std::min(end + 1, if_none_match.size()));
    }
    return false;
}

}  // namespace pabochan
