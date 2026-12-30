#include "markup/utf8.hpp"

#include <algorithm>
#include <iterator>

namespace pabochan::utf8 {
namespace {

struct Range {
    char32_t first;
    char32_t last;
};

#include "markup/letters.inc"

bool IsContinuation(char c) { return (static_cast<unsigned char>(c) & 0xC0) == 0x80; }

}  // namespace

Rune DecodeFirst(std::string_view s) {
    if (s.empty()) return {kError, 0};
    const auto lead = static_cast<unsigned char>(s[0]);
    if (lead < 0x80) return {lead, 1};

    const std::size_t size = lead >= 0xF0 ? 4 : lead >= 0xE0 ? 3 : 2;
    if (lead < 0xC2 || lead > 0xF4 || s.size() < size) return {kError, 1};
    char32_t value = lead & (0x7Fu >> size);
    for (std::size_t i = 1; i < size; ++i) {
        if (!IsContinuation(s[i])) return {kError, 1};
        value = value << 6 | (static_cast<unsigned char>(s[i]) & 0x3Fu);
    }
    const bool overlong = (size == 3 && value < 0x800) || (size == 4 && value < 0x10000);
    if (overlong || value > 0x10FFFF || (value >= 0xD800 && value <= 0xDFFF)) return {kError, 1};
    return {value, size};
}

Rune DecodeLast(std::string_view s) {
    if (s.empty()) return {kError, 0};
    const std::size_t limit = std::min<std::size_t>(s.size(), 4);
    for (std::size_t size = 1; size <= limit; ++size) {
        if (IsContinuation(s[s.size() - size])) continue;
        const Rune rune = DecodeFirst(s.substr(s.size() - size));
        return rune.size == size ? rune : Rune{kError, 1};
    }
    return {kError, 1};
}

bool IsSpace(char32_t r) {
    return (r >= '\t' && r <= '\r') || r == ' ' || r == 0x85 || r == 0xA0 || r == 0x1680 || (r >= 0x2000 && r <= 0x200A) ||
           r == 0x2028 || r == 0x2029 || r == 0x202F || r == 0x205F || r == 0x3000;
}

bool IsLetterOrDigit(char32_t r) {
    if (r < 0x80) return (r >= '0' && r <= '9') || ((r | 0x20) >= 'a' && (r | 0x20) <= 'z');
    const auto* range = std::lower_bound(
        std::begin(kLettersAndDigits), std::end(kLettersAndDigits), r, [](const Range& a, char32_t b) { return a.last < b; }
    );
    return range != std::end(kLettersAndDigits) && range->first <= r;
}

std::string_view TrimSpace(std::string_view s) {
    while (!s.empty()) {
        const Rune rune = DecodeFirst(s);
        if (!IsSpace(rune.value)) break;
        s.remove_prefix(rune.size);
    }
    while (!s.empty()) {
        const Rune rune = DecodeLast(s);
        if (!IsSpace(rune.value)) break;
        s.remove_suffix(rune.size);
    }
    return s;
}

}  // namespace pabochan::utf8
