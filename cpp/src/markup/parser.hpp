#pragma once

#include <array>
#include <charconv>
#include <cstddef>
#include <cstdint>
#include <string_view>

#include "markup/markup.hpp"
#include "markup/url.hpp"
#include "markup/utf8.hpp"

namespace pabochan {

inline constexpr std::string_view kSharedRoomText =
    "In the shared room everyone takes turns adding videos, up to 15 minutes each.";

// Walks the body once and reports it in order, so a page is written without building the tree.
// Sink has Open(kind), Close(kind) and Leaf(kind, text, id). Nesting is at most one level per mark plus a quote.
template <class Sink>
class MarkupParser {
public:
    using Kind = Node::Kind;

    explicit MarkupParser(Sink& sink) : sink_(sink) {}

    void Parse(std::string_view body) {
        bool fences_left = true;
        for (std::size_t start = 0;;) {
            const auto end = body.find('\n', start);
            const auto line = body.substr(start, end - start);
            const bool last = end == kNone;
            if (fences_left && !last && line.starts_with(kFence)) {
                const auto closing = ClosingFence(body, end + 1);
                if (closing.begin != kNone) {
                    const auto text_end = closing.begin == end + 1 ? closing.begin : closing.begin - 1;
                    sink_.Leaf(Kind::kCodeBlock, body.substr(end + 1, text_end - end - 1), 0);
                    if (closing.end == kNone) return;
                    start = closing.end + 1;
                    continue;
                }
                fences_left = false;
            }
            Line(line);
            if (last) return;
            sink_.Leaf(Kind::kBreak, {}, 0);
            start = end + 1;
        }
    }

private:
    static constexpr auto kNone = std::string_view::npos;
    static constexpr std::string_view kFence = "```";
    static constexpr std::int64_t kMaxRolls = 5;

    struct Pair {
        std::string_view mark;
        Kind kind;
    };
    static constexpr Pair kPairs[] = {
        {"**", Kind::kBold}, {"~~", Kind::kStrike}, {"||", Kind::kSpoiler}, {"%%", Kind::kSpoiler}, {"*", Kind::kItalic},
    };

    static constexpr auto kSpecial = [] {
        std::array<bool, 256> table{};
        for (const unsigned char c : {'@', '`', '>', 'h', '*', '~', '|', '%'}) table[c] = true;
        return table;
    }();

    struct Lines {
        std::size_t begin;
        std::size_t end;
    };

    // A size of zero means nothing starts here. For a pair, text is what the marks surround.
    struct Token {
        Kind kind{};
        std::string_view text;
        std::int64_t id{};
        std::size_t size{};
        int mark{};
    };

    static Lines ClosingFence(std::string_view body, std::size_t start) {
        for (;;) {
            const auto end = body.find('\n', start);
            if (utf8::TrimSpace(body.substr(start, end - start)) == kFence) return {start, end};
            if (end == kNone) return {kNone, kNone};
            start = end + 1;
        }
    }

    static bool IsDigit(char c) { return c >= '0' && c <= '9'; }
    static bool IsNameChar(char c) { return IsDigit(c) || ((c | 0x20) >= 'a' && (c | 0x20) <= 'z') || c == '_'; }

    static std::size_t CountDigits(std::string_view s, std::size_t max) {
        std::size_t n = 0;
        while (n < s.size() && n < max && IsDigit(s[n])) ++n;
        return n;
    }

    static std::int64_t Number(std::string_view digits) {
        std::int64_t value = 0;
        std::from_chars(digits.data(), digits.data() + digits.size(), value);
        return value;
    }

    // ^/roll (\d{1,3})-(\d{1,3})$ with a rising range
    static bool IsRoll(std::string_view s) {
        if (!s.starts_with("/roll ")) return false;
        s.remove_prefix(6);
        const auto from = CountDigits(s, 3);
        if (from == 0 || from >= s.size() || s[from] != '-') return false;
        const auto to = s.substr(from + 1);
        return !to.empty() && CountDigits(to, 3) == to.size() && Number(s.substr(0, from)) < Number(to);
    }

    // ^/flip (\d{1,2})%$
    static bool IsFlip(std::string_view s) {
        if (!s.starts_with("/flip ") || !s.ends_with('%')) return false;
        s = s.substr(6, s.size() - 7);
        return !s.empty() && CountDigits(s, 2) == s.size();
    }

    // ^>>(\d{1,18})
    static std::string_view RefDigits(std::string_view s) {
        return s.starts_with(">>") ? s.substr(2, CountDigits(s.substr(2), 18)) : std::string_view{};
    }

    // ^@[A-Za-z0-9_]{2}\*+[A-Za-z0-9_]
    static std::size_t MaskedNameSize(std::string_view s) {
        if (s.size() < 5 || s[0] != '@' || !IsNameChar(s[1]) || !IsNameChar(s[2]) || s[3] != '*') return 0;
        const auto end = s.find_first_not_of('*', 3);
        return end != kNone && IsNameChar(s[end]) ? end + 1 : 0;
    }

    // Stars inside masked usernames cannot close surrounding emphasis.
    static std::size_t ClosingMark(std::string_view s, std::string_view mark) {
        for (std::size_t start = 0;;) {
            const auto i = s.find(mark, start);
            if (i == kNone || mark[0] != '*' || i < 3 || s[i - 3] != '@') return i;
            const auto name = MaskedNameSize(s.substr(i - 3));
            if (name == 0) return i;
            start = i - 3 + name;
        }
    }

    static std::string_view FindUrl(std::string_view s, std::size_t i) {
        auto link = s.substr(i);
        const std::size_t scheme = link.starts_with("https://") ? 8 : link.starts_with("http://") ? 7 : 0;
        if (scheme == 0) return {};
        if (i > 0 && utf8::IsLetterOrDigit(utf8::DecodeLast(s.substr(0, i)).value)) return {};
        link = link.substr(0, link.find_first_of("\t\n\f\r <>\""));
        for (const std::string_view mark : {"**", "~~", "||", "%%"}) link = link.substr(0, link.find(mark));
        link = link.substr(0, link.find_last_not_of(".,:;!?'*`") + 1);
        if (link.ends_with(')') && link.find('(') == kNone) link = link.substr(0, link.find_last_not_of(").,") + 1);
        return link.size() > scheme && IsValidLink(link) ? link : std::string_view{};
    }

    static Token Match(std::string_view s, std::size_t i, int open) {
        const auto rest = s.substr(i);
        if (rest[0] == '`') {
            const auto end = rest.find('`', 1);
            if (end != kNone && end > 1) return {Kind::kCode, rest.substr(1, end - 1), 0, end + 1, 0};
        } else if (rest[0] == '>') {
            const auto digits = RefDigits(rest);
            if (!digits.empty()) return {Kind::kRef, {}, Number(digits), digits.size() + 2, 0};
        } else if (rest[0] == 'h') {
            const auto link = FindUrl(s, i);
            if (!link.empty()) return {Kind::kUrl, link, 0, link.size(), 0};
        }
        int bit = 1;
        for (const auto& [mark, kind] : kPairs) {
            const int current = bit;
            bit <<= 1;
            if ((open & current) != 0 || !rest.starts_with(mark)) continue;
            const auto after = rest.substr(mark.size());
            const auto end = ClosingMark(after, mark);
            if (end == kNone || end == 0) continue;
            const auto inner = after.substr(0, end);
            if (utf8::IsSpace(utf8::DecodeFirst(after).value) || utf8::IsSpace(utf8::DecodeLast(inner).value)) continue;
            return {kind, inner, 0, end + 2 * mark.size(), current};
        }
        return {};
    }

    void Line(std::string_view s) {
        if (rolls_ < kMaxRolls && s.starts_with('/')) {
            const bool roll = IsRoll(s);
            if (roll || IsFlip(s)) {
                sink_.Leaf(roll ? Kind::kRoll : Kind::kFlip, s.substr(6), rolls_++);
                return;
            }
        }
        if (s.starts_with('>') && RefDigits(s).empty()) {
            sink_.Open(Kind::kQuote);
            Inline(s, 0);
            sink_.Close(Kind::kQuote);
            return;
        }
        Inline(s, 0);
    }

    // open is a bit set of the marks already open around the text.
    void Inline(std::string_view s, int open) {
        std::size_t start = 0;
        const auto flush = [&](std::size_t end) {
            if (end > start) sink_.Leaf(Kind::kText, s.substr(start, end - start), 0);
        };
        for (std::size_t i = 0; i < s.size();) {
            if (!kSpecial[static_cast<unsigned char>(s[i])]) {
                ++i;
                continue;
            }
            if (s[i] == '@') {
                const auto name = MaskedNameSize(s.substr(i));
                i += name == 0 ? 1 : name;
                continue;
            }
            const Token token = Match(s, i, open);
            if (token.size == 0) {
                ++i;
                continue;
            }
            flush(i);
            if (token.mark == 0) {
                sink_.Leaf(token.kind, token.text, token.id);
            } else {
                sink_.Open(token.kind);
                Inline(token.text, open | token.mark);
                sink_.Close(token.kind);
            }
            i += token.size;
            start = i;
        }
        flush(s.size());
    }

    Sink& sink_;
    std::int64_t rolls_{};
};

}  // namespace pabochan
