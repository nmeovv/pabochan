#include "view/format.hpp"

#include <algorithm>
#include <array>
#include <cstddef>

#include "view/html.hpp"

namespace pabochan::view {
namespace {

using std::chrono::floor;
using std::chrono::sys_days;
using std::chrono::sys_seconds;
using std::chrono::year_month_day;

constexpr std::array<std::string_view, 12> kMonthsEn{
    "January", "February", "March",     "April",   "May",      "June",
    "July",    "August",   "September", "October", "November", "December",
};
constexpr std::array<std::string_view, 12> kMonthsRu{
    "Январь", "Февраль", "Март",     "Апрель",  "Май",    "Июнь",
    "Июль",   "Август",  "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
};
constexpr std::array<std::string_view, 12> kMonthsOfRu{
    "января", "февраля", "марта",    "апреля",  "мая",    "июня",
    "июля",   "августа", "сентября", "октября", "ноября", "декабря",
};
constexpr std::array<std::string_view, 7> kLongWeekdaysEn{
    "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
};
constexpr std::array<std::string_view, 7> kLongWeekdaysRu{
    "воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница", "суббота",
};
constexpr std::array<std::string_view, 7> kWeekdaysEn{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"};
constexpr std::array<std::string_view, 7> kWeekdaysRu{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"};

void AppendTwoDigits(std::string& out, std::int64_t n) {
    out.push_back(static_cast<char>('0' + n / 10 % 10));
    out.push_back(static_cast<char>('0' + n % 10));
}

void AppendYear(std::string& out, year_month_day date) {
    const int year = static_cast<int>(date.year());
    AppendTwoDigits(out, year / 100);
    AppendTwoDigits(out, year % 100);
}

int MonthOf(year_month_day date) { return static_cast<int>(static_cast<unsigned>(date.month())); }
int DayOf(year_month_day date) { return static_cast<int>(static_cast<unsigned>(date.day())); }

void AppendHourMinute(std::string& out, std::int64_t second_of_day) {
    AppendTwoDigits(out, second_of_day / 3600);
    out.push_back(':');
    AppendTwoDigits(out, second_of_day / 60 % 60);
}

char Lower(char c) { return c >= 'A' && c <= 'Z' ? static_cast<char>(c + ('a' - 'A')) : c; }

bool EqualIgnoringCase(std::string_view text, std::string_view lower) {
    return std::equal(text.begin(), text.end(), lower.begin(), lower.end(), [](char a, char b) { return Lower(a) == b; });
}

bool IsSafeUrl(std::string_view url) {
    const auto colon = url.find(':');
    if (colon == std::string_view::npos) return true;
    const auto scheme = url.substr(0, colon);
    if (scheme.find('/') != std::string_view::npos) return true;
    constexpr std::array<std::string_view, 6> kSchemes{"http", "https", "mailto", "tel", "ftp", "ftps"};
    return std::any_of(kSchemes.begin(), kSchemes.end(), [&](auto known) { return EqualIgnoringCase(scheme, known); });
}

}  // namespace

void AppendQueryEscaped(std::string& out, std::string_view text) {
    constexpr std::string_view kHex = "0123456789ABCDEF";
    for (const char c : text) {
        const bool plain = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' ||
                           c == '_' || c == '.' || c == '~';
        if (plain) {
            out.push_back(c);
        } else if (c == ' ') {
            out.push_back('+');
        } else {
            const auto byte = static_cast<unsigned char>(c);
            out.push_back('%');
            out.push_back(kHex[byte >> 4]);
            out.push_back(kHex[byte & 15]);
        }
    }
}

void AppendUrl(std::string& out, std::string_view url) {
    if (IsSafeUrl(url)) {
        AppendEscaped(out, url);
    } else {
        out.append("about:invalid#TemplFailedSanitizationURL");
    }
}

void AppendLinkPath(std::string& out, const Link& link) {
    Put(out, '/', Esc{link.board}, '/', link.thread_id, "?post=", link.post_id, "#p", link.post_id);
}

void AppendFileSize(std::string& out, Lang lang, std::int64_t bytes) {
    constexpr std::int64_t kMegabyte = 1 << 20;
    if (bytes < kMegabyte) {
        Put(out, std::max<std::int64_t>(1, bytes >> 10), lang == Lang::kEn ? " KB" : " КБ");
        return;
    }
    char buffer[32];
    const double size = static_cast<double>(bytes) / static_cast<double>(kMegabyte);
    const auto end = std::to_chars(buffer, buffer + sizeof buffer, size, std::chars_format::fixed, 1).ptr;
    if (lang == Lang::kRu) std::replace(buffer, end, '.', ',');
    Put(out, std::string_view(buffer, static_cast<std::size_t>(end - buffer)), lang == Lang::kEn ? " MB" : " МБ");
}

void AppendFileLength(std::string& out, std::int64_t duration_ms) {
    const auto seconds = duration_ms / 1000;
    Put(out, seconds / 60, ':');
    AppendTwoDigits(out, seconds % 60);
}

void AppendDate(std::string& out, sys_days day) {
    const year_month_day date{day};
    AppendYear(out, date);
    out.push_back('-');
    AppendTwoDigits(out, MonthOf(date));
    out.push_back('-');
    AppendTwoDigits(out, DayOf(date));
}

void AppendTimestamp(std::string& out, Time at) {
    const auto seconds = floor<std::chrono::seconds>(at);
    const auto day = floor<std::chrono::days>(seconds);
    const auto second_of_day = (seconds - day).count();
    AppendDate(out, day);
    out.push_back('T');
    AppendHourMinute(out, second_of_day);
    out.push_back(':');
    AppendTwoDigits(out, second_of_day % 60);
    out.push_back('Z');
}

void AppendKoreanHour(std::string& out, Time at) {
    const auto local = floor<std::chrono::seconds>(at) + std::chrono::hours{9};
    AppendHourMinute(out, (local - floor<std::chrono::days>(local)).count());
}

std::string_view MonthName(Lang lang, int month) {
    return (lang == Lang::kEn ? kMonthsEn : kMonthsRu)[static_cast<std::size_t>(month - 1)];
}

void AppendDayName(std::string& out, Lang lang, sys_days day, bool year) {
    const year_month_day date{day};
    const auto weekday = std::chrono::weekday{day}.c_encoding();
    if (lang == Lang::kEn) {
        Put(out, MonthName(lang, MonthOf(date)), ' ', DayOf(date), ", ");
        if (year) {
            AppendYear(out, date);
            out.append(", ");
        }
        out.append(kLongWeekdaysEn[weekday]);
        return;
    }
    Put(out, DayOf(date), ' ', kMonthsOfRu[static_cast<std::size_t>(MonthOf(date) - 1)]);
    if (year) Put(out, ' ', static_cast<int>(date.year()));
    Put(out, ", ", kLongWeekdaysRu[weekday]);
}

void Clock::AppendStamp(std::string& out, Lang lang, Time at) {
    const auto seconds = floor<std::chrono::seconds>(at);
    if (seconds < begin_ || seconds >= end_) {
        const auto info = zone_->get_info(seconds);
        begin_ = info.begin;
        end_ = info.end;
        offset_ = info.offset;
    }
    const sys_seconds local = seconds + offset_;
    const auto day = floor<std::chrono::days>(local);
    const year_month_day date{day};
    out.append("<time datetime=\"");
    AppendTimestamp(out, at);
    out.append("\">");
    AppendTwoDigits(out, DayOf(date));
    out.push_back('/');
    AppendTwoDigits(out, MonthOf(date));
    out.push_back('/');
    AppendTwoDigits(out, static_cast<int>(date.year()) % 100);
    Put(out, ' ', (lang == Lang::kEn ? kWeekdaysEn : kWeekdaysRu)[std::chrono::weekday{day}.c_encoding()], ' ');
    AppendHourMinute(out, (local - day).count());
    out.append("</time>");
}

}  // namespace pabochan::view
