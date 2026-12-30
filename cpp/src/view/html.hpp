#pragma once

#include <charconv>
#include <concepts>
#include <cstddef>
#include <string>
#include <string_view>

#include "i18n/i18n.hpp"
#include "markup/markup.hpp"
#include "model/model.hpp"

// A macro, so that an icon joins the literals around it at compile time.
#define PABOCHAN_GLYPH(path)                                                                              \
    "<svg width=\"20\" height=\"20\" viewBox=\"0 0 24 24\" fill=\"none\" stroke=\"currentColor\""          \
    " stroke-width=\"2\" stroke-linecap=\"round\" stroke-linejoin=\"round\" aria-hidden=\"true\"><path d=\"" path \
    "\"></path></svg>"

namespace pabochan::view {

// Text from the data: goes out escaped.
struct Esc {
    std::string_view text;
};

inline void Append(std::string& out, std::string_view html) { out.append(html); }
inline void Append(std::string& out, char c) { out.push_back(c); }
inline void Append(std::string& out, Esc value) { AppendEscaped(out, value.text); }

template <std::integral T>
void Append(std::string& out, T number) {
    char buffer[24];
    const auto end = std::to_chars(buffer, buffer + sizeof buffer, number).ptr;
    out.append(buffer, static_cast<std::size_t>(end - buffer));
}

// Strings go out as they are; wrap everything that is not ready HTML in Esc.
template <typename... Parts>
void Put(std::string& out, const Parts&... parts) {
    (Append(out, parts), ...);
}

inline Esc Text(Lang lang, std::string_view english) { return {Tr(lang, english)}; }

}  // namespace pabochan::view
