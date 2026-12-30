#pragma once

#include <cstddef>
#include <string_view>

namespace pabochan::utf8 {

inline constexpr char32_t kError = 0xFFFD;

struct Rune {
    char32_t value{};
    std::size_t size{};
};

// Same as utf8.DecodeRuneInString and DecodeLastRuneInString of Go: a bad byte is kError of size 1.
Rune DecodeFirst(std::string_view s);
Rune DecodeLast(std::string_view s);

bool IsSpace(char32_t r);
bool IsLetterOrDigit(char32_t r);
std::string_view TrimSpace(std::string_view s);

}  // namespace pabochan::utf8
