#pragma once

#include <chrono>
#include <cstdint>
#include <string>
#include <string_view>

#include "model/model.hpp"

namespace pabochan::view {

// url.QueryEscape
void AppendQueryEscaped(std::string& out, std::string_view text);

// templ.URL and escaping: an address with an unknown scheme becomes about:invalid.
void AppendUrl(std::string& out, std::string_view url);

// Link.Path
void AppendLinkPath(std::string& out, const Link& link);

void AppendFileSize(std::string& out, Lang lang, std::int64_t bytes);
void AppendFileLength(std::string& out, std::int64_t duration_ms);

// time.RFC3339 in UTC
void AppendTimestamp(std::string& out, Time at);
// time.DateOnly
void AppendDate(std::string& out, std::chrono::sys_days day);
void AppendKoreanHour(std::string& out, Time at);
void AppendDayName(std::string& out, Lang lang, std::chrono::sys_days day, bool year);
std::string_view MonthName(Lang lang, int month);

// Prints times in one zone. Remembers the last offset, because the zone lookup is slow.
class Clock {
public:
    explicit Clock(const std::chrono::time_zone* zone) : zone_(zone) {}

    void AppendStamp(std::string& out, Lang lang, Time at);

private:
    const std::chrono::time_zone* zone_;
    std::chrono::sys_seconds begin_{};
    std::chrono::sys_seconds end_{};
    std::chrono::seconds offset_{};
};

}  // namespace pabochan::view
