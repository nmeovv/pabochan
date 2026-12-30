#include "i18n/i18n.hpp"

#include <algorithm>
#include <array>
#include <bit>
#include <cstddef>
#include <cstring>
#include <iterator>
#include <type_traits>

namespace pabochan {
namespace {

struct Translation {
    std::string_view english;
    std::string_view russian;
};

struct Forms {
    std::string_view one;
    std::string_view many;
    std::string_view russian[3];
};

#include "i18n/strings.inc"

static_assert(std::endian::native == std::endian::little);

constexpr std::uint64_t Load(const char* p, std::size_t size) {
    std::uint64_t v = 0;
    if (!std::is_constant_evaluated() && size == 8) {
        std::memcpy(&v, p, 8);
        return v;
    }
    for (std::size_t i = 0; i < size; ++i) v |= std::uint64_t{static_cast<unsigned char>(p[i])} << (8 * i);
    return v;
}

// Length and both ends tell nearly all keys apart, so the middle is not read.
constexpr std::size_t Hash(std::string_view s) {
    const std::size_t part = std::min<std::size_t>(s.size(), 8);
    const std::uint64_t head = Load(s.data(), part);
    const std::uint64_t tail = Load(s.data() + s.size() - part, part);
    const std::uint64_t mixed = (head ^ s.size()) * 0x9E3779B97F4A7C15u + tail;
    return static_cast<std::size_t>((mixed * 0xD6E8FEB86659FD93u) >> 54);
}

constexpr std::size_t kSlots = 1024;
static_assert(std::size(kRussian) * 2 < kSlots);

consteval std::array<std::uint16_t, kSlots> BuildIndex() {
    std::array<std::uint16_t, kSlots> index{};
    for (std::size_t i = 0; i < std::size(kRussian); ++i) {
        std::size_t slot = Hash(kRussian[i].english);
        while (index[slot] != 0) slot = (slot + 1) % kSlots;
        index[slot] = static_cast<std::uint16_t>(i + 1);
    }
    return index;
}

constexpr auto kIndex = BuildIndex();

}  // namespace

std::string_view Tr(Lang lang, std::string_view english) {
    if (lang != Lang::kRu) return english;
    for (std::size_t slot = Hash(english); kIndex[slot] != 0; slot = (slot + 1) % kSlots) {
        const Translation& found = kRussian[kIndex[slot] - 1];
        if (found.english == english) return found.russian;
    }
    return english;
}

std::string Plural(Lang lang, std::int64_t count, std::string_view one) {
    static constexpr Forms kUnknown{};
    const auto* found = std::find_if(std::begin(kPlurals), std::end(kPlurals), [&](const Forms& f) { return f.one == one; });
    const Forms& forms = found == std::end(kPlurals) ? kUnknown : *found;

    std::string_view form;
    if (lang != Lang::kRu) {
        form = count == 1 ? one : forms.many;
    } else {
        form = forms.russian[2];
        const auto tens = count % 100;
        const auto units = count % 10;
        if (tens < 11 || tens > 14) {
            if (units == 1) form = forms.russian[0];
            if (units >= 2 && units <= 4) form = forms.russian[1];
        }
    }
    std::string out = std::to_string(count);
    out += ' ';
    out += form;
    return out;
}

}  // namespace pabochan
