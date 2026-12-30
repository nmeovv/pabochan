#pragma once

#include <algorithm>
#include <array>
#include <cstdint>
#include <string_view>

namespace pabochan::view {

// A group emblem at /static/icons/<slug>.png.
struct Icon {
    std::string_view slug;
    std::string_view label;
};

inline constexpr std::array<Icon, 38> kIcons{{
    {"a2olite", "A2O Lite"},
    {"aespa", "aespa"},
    {"artms", "ARTMS"},
    {"atheart", "AtHeart"},
    {"babydontcry", "Baby DONT Cry"},
    {"babymonster", "BabyMonster"},
    {"badvillain", "BadVillain"},
    {"cosmosy", "cosmosy"},
    {"fromis9", "fromis_9"},
    {"hearts2hearts", "Hearts2Hearts"},
    {"heartofwoman", "Heart of Woman"},
    {"hitgs", "HITGS"},
    {"idle", "i-dle"},
    {"ifeye", "ifeye"},
    {"illit", "ILLIT"},
    {"ive", "IVE"},
    {"izna", "izna"},
    {"kiiikiii", "KiiiKiii"},
    {"kiiras", "Kiiras"},
    {"kissoflife", "Kiss of Life"},
    {"lesserafim", "LE SSERAFIM"},
    {"madein", "Madein"},
    {"meovv", "Meovv"},
    {"newjeans", "NewJeans"},
    {"nmixx", "NMIXX"},
    {"oddyouth", "Odd Youth"},
    {"qwer", "QWER"},
    {"redvelvet", "Red Velvet"},
    {"rescene", "Rescene"},
    {"saymyname", "Say My Name"},
    {"stayc", "STAYC"},
    {"triples", "tripleS"},
    {"tuide", "TUIDE"},
    {"twice", "Twice"},
    {"unchild", "UNCHILD"},
    {"uspeer", "USPEER"},
    {"vvup", "VVUP"},
    {"youngposse", "Young Posse"},
}};

inline constexpr std::array<std::string_view, 21> kReactionChoices{
    "👍", "👎", "❤", "🔥", "🥰", "👏", "😁",
    "🤣", "😢", "🤔", "🤡", "💀", "👀", "😭",
    "🤬", "💯", "🤮", "💔", "🤯", "😍", "🫡",
};

inline const Icon* FindIcon(std::string_view slug) {
    if (slug.empty()) return nullptr;
    const auto it = std::find_if(kIcons.begin(), kIcons.end(), [&](const Icon& icon) { return icon.slug == slug; });
    return it == kIcons.end() ? nullptr : &*it;
}

inline bool CanReact(std::string_view emoji) {
    return std::find(kReactionChoices.begin(), kReactionChoices.end(), emoji) != kReactionChoices.end();
}

inline constexpr std::int64_t PollPercent(std::int64_t votes, std::int64_t total) {
    if (total <= 0 || votes <= 0) return 0;
    return (votes * 100 + total / 2) / total;
}

}  // namespace pabochan::view
