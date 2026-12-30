#include "markup/url.hpp"

#include <algorithm>
#include <cstddef>
#include <initializer_list>
#include <optional>

namespace pabochan {
namespace {

constexpr auto kNone = std::string_view::npos;

bool IsDigit(char c) { return c >= '0' && c <= '9'; }
bool IsLower(char c) { return c >= 'a' && c <= 'z'; }
bool IsAlnum(char c) { return IsDigit(c) || IsLower(c) || (c >= 'A' && c <= 'Z'); }

int HexValue(char c) {
    if (IsDigit(c)) return c - '0';
    if (c >= 'a' && c <= 'f') return c - 'a' + 10;
    if (c >= 'A' && c <= 'F') return c - 'A' + 10;
    return -1;
}

// The byte written as %XX at position i, or -1.
int EscapedByte(std::string_view s, std::size_t i) {
    if (i + 2 >= s.size()) return -1;
    const int high = HexValue(s[i + 1]);
    const int low = HexValue(s[i + 2]);
    return high < 0 || low < 0 ? -1 : high * 16 + low;
}

bool ValidEscapes(std::string_view s) {
    for (auto i = s.find('%'); i != kNone; i = s.find('%', i + 3)) {
        if (EscapedByte(s, i) < 0) return false;
    }
    return true;
}

struct Parts {
    std::string_view authority;
    std::string_view path;
    std::string_view query;
    std::string_view fragment;
};

Parts Split(std::string_view link) {
    Parts parts;
    link.remove_prefix(link.find("//") + 2);
    if (const auto i = link.find('#'); i != kNone) {
        parts.fragment = link.substr(i + 1);
        link = link.substr(0, i);
    }
    if (const auto i = link.find('?'); i != kNone) {
        parts.query = link.substr(i + 1);
        link = link.substr(0, i);
    }
    const auto slash = std::min(link.find('/'), link.size());
    parts.authority = link.substr(0, slash);
    parts.path = link.substr(slash);
    return parts;
}

bool ValidPort(std::string_view s) {
    return s.empty() || (s[0] == ':' && std::all_of(s.begin() + 1, s.end(), IsDigit));
}

bool ValidUserinfo(std::string_view s) {
    static constexpr std::string_view kMarks = "-._:~!$&'()*+,;=%@";
    return std::all_of(s.begin(), s.end(), [](char c) { return IsAlnum(c) || kMarks.find(c) != kNone; }) && ValidEscapes(s);
}

bool AllowedInHost(unsigned char c) {
    static constexpr std::string_view kForbidden = "#%/?@\\^`{|}\x7F";
    return c > ' ' && c < 0x80 && kForbidden.find(static_cast<char>(c)) == kNone;
}

// Outside an IPv6 zone only bytes above ASCII and the percent sign may be escaped.
bool ValidHostText(std::string_view s, bool zone) {
    for (std::size_t i = 0; i < s.size(); ++i) {
        const auto c = static_cast<unsigned char>(s[i]);
        if (c != '%') {
            if (c < 0x80 && !AllowedInHost(c)) return false;
            continue;
        }
        const int byte = EscapedByte(s, i);
        if (byte < 0) return false;
        const bool percent = byte == '%';
        if (zone ? !percent && byte != ' ' && !AllowedInHost(static_cast<unsigned char>(byte)) : byte < 0x80 && !percent) {
            return false;
        }
        i += 2;
    }
    return true;
}

bool ValidIpv4(std::string_view s) {
    int dots = 0;
    int digits = 0;
    int value = 0;
    for (const char c : s) {
        if (c == '.') {
            if (digits == 0 || ++dots > 3) return false;
            digits = value = 0;
        } else {
            if (!IsDigit(c) || (digits == 1 && value == 0)) return false;
            value = value * 10 + (c - '0');
            ++digits;
            if (value > 255) return false;
        }
    }
    return dots == 3 && digits > 0;
}

bool ValidIpv6(std::string_view s) {
    // Go takes the text for IPv4 when a dot comes first, and IPv4 in brackets is an error.
    if (const auto i = s.find_first_of(".:"); i == kNone || s[i] == '.') return false;

    bool ellipsis = false;
    if (s.starts_with("::")) {
        ellipsis = true;
        s.remove_prefix(2);
        if (s.empty()) return true;
    }
    int bytes = 0;
    while (bytes < 16) {
        std::size_t digits = 0;
        while (digits < s.size() && HexValue(s[digits]) >= 0) ++digits;
        if (digits == 0 || digits > 4) return false;
        if (digits < s.size() && s[digits] == '.') {
            if ((!ellipsis && bytes != 12) || bytes > 12 || !ValidIpv4(s)) return false;
            bytes += 4;
            s = {};
            break;
        }
        bytes += 2;
        s.remove_prefix(digits);
        if (s.empty()) break;
        if (s[0] != ':' || s.size() == 1) return false;
        s.remove_prefix(1);
        if (s[0] == ':') {
            if (ellipsis) return false;
            ellipsis = true;
            s.remove_prefix(1);
            if (s.empty()) break;
        }
    }
    return s.empty() && (bytes < 16) == ellipsis;
}

bool ValidHost(std::string_view host) {
    const auto open = host.rfind('[');
    if (open == kNone) {
        const auto colon = host.find(':');
        return (colon == kNone || ValidPort(host.substr(colon))) && ValidHostText(host, false);
    }
    const auto close = host.rfind(']');
    if (open != 0 || close == kNone || !ValidPort(host.substr(close + 1))) return false;

    const auto address = host.substr(1, close - 1);
    const auto percent = address.find("%25");
    if (percent == kNone) return ValidIpv6(address);
    const auto zone = address.substr(percent);
    return zone.size() > 3 && ValidHostText(zone, true) && ValidIpv6(address.substr(0, percent));
}

// The host in lower case without the port. Longer than any known host means no match, so it stays empty.
class HostName {
public:
    explicit HostName(std::string_view host) {
        const auto colon = host.find(':');
        if (colon != kNone && colon + 1 != host.size()) return;
        host = host.substr(0, colon);
        for (std::size_t i = 0; i < host.size(); ++i) {
            if (size_ == sizeof(text_)) {
                size_ = 0;
                return;
            }
            char c = host[i];
            if (c >= 'A' && c <= 'Z') c = static_cast<char>(c | 0x20);
            if (static_cast<unsigned char>(c) >= 0x80 || c == '%') c = FoldToAscii(host, i);
            text_[size_++] = c;
        }
    }

    std::string_view View() const { return {text_, size_}; }

private:
    static int NextByte(std::string_view host, std::size_t& i) {
        if (i >= host.size()) return -1;
        if (host[i] != '%') return static_cast<unsigned char>(host[i++]);
        const int byte = EscapedByte(host, i);
        i += 3;
        return byte;
    }

    // The Kelvin sign and the dotted capital I are the only letters whose lower case in Go is ASCII.
    static char FoldToAscii(std::string_view host, std::size_t& i) {
        std::size_t next = i;
        const int first = NextByte(host, next);
        const int second = NextByte(host, next);
        char folded = '\0';
        if (first == 0xC4 && second == 0xB0) folded = 'i';
        if (first == 0xE2 && second == 0x84 && NextByte(host, next) == 0xAA) folded = 'k';
        if (folded != '\0') i = next - 1;
        return folded;
    }

    char text_[32];
    std::size_t size_{};
};

bool OneOf(std::string_view s, std::initializer_list<std::string_view> list) {
    return std::find(list.begin(), list.end(), s) != list.end();
}

bool Skip(std::string_view& s, std::string_view prefix) {
    if (!s.starts_with(prefix)) return false;
    s.remove_prefix(prefix.size());
    return true;
}

template <class Predicate>
std::string_view TakeWhile(std::string_view& s, Predicate predicate) {
    const auto end = std::find_if_not(s.begin(), s.end(), predicate);
    const auto taken = s.substr(0, static_cast<std::size_t>(end - s.begin()));
    s.remove_prefix(taken.size());
    return taken;
}

bool IsEnd(std::string_view s) { return s.empty() || s == "/"; }

bool IsYoutubeId(std::string_view s) {
    return s.size() == 11 && std::all_of(s.begin(), s.end(), [](char c) { return IsAlnum(c) || c == '_' || c == '-'; });
}

std::optional<std::string> UnescapeQuery(std::string_view s) {
    if (!ValidEscapes(s)) return std::nullopt;
    std::string out;
    for (std::size_t i = 0; i < s.size(); ++i) {
        if (s[i] == '%') {
            out += static_cast<char>(EscapedByte(s, i));
            i += 2;
        } else {
            out += s[i] == '+' ? ' ' : s[i];
        }
    }
    return out;
}

// Same as u.Query().Get("v").
std::string VideoParameter(std::string_view query) {
    constexpr std::ptrdiff_t kMaxSeparators = 9999;
    if (std::count(query.begin(), query.end(), '&') > kMaxSeparators) return {};
    while (!query.empty()) {
        const auto end = std::min(query.find('&'), query.size());
        const auto pair = query.substr(0, end);
        query.remove_prefix(std::min(end + 1, query.size()));
        if (pair.find(';') != kNone) continue;
        const auto equals = std::min(pair.find('='), pair.size());
        if (UnescapeQuery(pair.substr(0, equals)) != "v") continue;
        if (auto value = UnescapeQuery(pair.substr(std::min(equals + 1, pair.size())))) return *std::move(value);
    }
    return {};
}

Media Youtube(std::string_view host, std::string_view path, std::string_view query) {
    std::string id;
    if (host != "youtu.be" && path == "/watch") {
        id = VideoParameter(query);
    } else {
        Skip(path, "/");
        if (host != "youtu.be" && !Skip(path, "shorts/") && !Skip(path, "embed/") && !Skip(path, "live/")) return {};
        if (path.ends_with('/')) path.remove_suffix(1);
        id = path;
    }
    if (!IsYoutubeId(id)) return {};
    return {"youtube", std::move(id)};
}

Media Spotify(std::string_view path) {
    if (!Skip(path, "/")) return {};
    if (Skip(path, "intl-")) {
        const auto region = TakeWhile(path, [](char c) { return IsLower(c) || c == '-'; });
        if (region.empty() || !Skip(path, "/")) return {};
    }
    Skip(path, "embed/");
    for (const std::string_view kind : {"track", "album", "playlist"}) {
        if (!Skip(path, kind)) continue;
        if (!Skip(path, "/")) return {};
        const auto id = TakeWhile(path, IsAlnum);
        if (id.size() != 22 || !IsEnd(path)) return {};
        return {kind, std::string{id}};
    }
    return {};
}

Media Imgur(std::string_view path) {
    if (!Skip(path, "/")) return {};
    const auto id = TakeWhile(path, IsAlnum);
    if (id.size() < 5 || id.size() > 12) return {};
    if (Skip(path, ".") && !OneOf(TakeWhile(path, IsAlnum), {"jpg", "jpeg", "png", "gif", "gifv", "mp4"})) return {};
    if (!IsEnd(path)) return {};
    return {"imgur", std::string{id}};
}

bool IsXHost(std::string_view host) {
    if (!host.ends_with(".com")) return false;
    host.remove_suffix(4);
    if (const auto dot = host.find('.'); dot != kNone) {
        if (!OneOf(host.substr(0, dot), {"www", "mobile", "m", "g", "d", "c"})) return false;
        host.remove_prefix(dot + 1);
    }
    return OneOf(host, {"x", "twitter", "fxtwitter", "fixupx", "vxtwitter", "fixvx", "twittpr"});
}

Media X(std::string_view path) {
    if (!Skip(path, "/")) return {};
    if (!Skip(path, "i/web/")) {
        const auto user = TakeWhile(path, [](char c) { return IsAlnum(c) || c == '_'; });
        if (user.empty() || user.size() > 15 || !Skip(path, "/")) return {};
    }
    if (!Skip(path, "status/")) return {};
    const auto id = TakeWhile(path, IsDigit);
    if (id.empty() || id.size() > 20 || id[0] == '0' || !IsEnd(path)) return {};
    return {"x", std::string{id}};
}

}  // namespace

bool IsValidLink(std::string_view link) {
    const auto beforeFragment = link.substr(0, link.find('#'));
    if (std::any_of(beforeFragment.begin(), beforeFragment.end(), [](unsigned char c) { return c < ' ' || c == 0x7F; })) {
        return false;
    }
    const Parts parts = Split(link);
    std::string_view host = parts.authority;
    if (const auto at = host.rfind('@'); at != kNone) {
        if (!ValidUserinfo(host.substr(0, at))) return false;
        host.remove_prefix(at + 1);
    }
    return !host.empty() && ValidHost(host) && ValidEscapes(parts.path) && ValidEscapes(parts.fragment);
}

Media MediaPreview(std::string_view link) {
    // Go matches EscapedPath, but a path it would change has characters that no pattern accepts, so the raw one is enough.
    const Parts parts = Split(link);
    if (parts.authority.find('@') != kNone) return {};
    const HostName name{parts.authority};
    const auto host = name.View();
    if (host == "open.spotify.com") return Spotify(parts.path);
    if (OneOf(host, {"imgur.com", "www.imgur.com", "m.imgur.com", "i.imgur.com"})) return Imgur(parts.path);
    if (OneOf(host, {"youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com", "www.youtube-nocookie.com", "youtu.be"})) {
        return Youtube(host, parts.path, parts.query);
    }
    return IsXHost(host) ? X(parts.path) : Media{};
}

}  // namespace pabochan
