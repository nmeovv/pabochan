#pragma once

// Plain data of the read-only pages, as in internal/board of the Go version. No userver and no I/O here.

#include <algorithm>
#include <chrono>
#include <cstdint>
#include <map>
#include <optional>
#include <string>
#include <vector>

namespace pabochan {

using Time = std::chrono::sys_time<std::chrono::microseconds>;

inline constexpr int kThreadsPerPage = 20;
inline constexpr int kPreviewReplies = 3;
inline constexpr int kReleaseLimit = 500;

enum class Lang { kEn, kRu };
enum class Theme { kNone, kLight, kDark };

// The order of the fields is the order of the columns in LoadBoards.
struct Board {
    std::string slug;
    std::string title;
    std::string description;
    std::string accent;
    std::int32_t max_files{};
    bool nsfw{};
    bool read_only{};
    bool staff_only{};
};

struct Link {
    std::int64_t post_id{};
    std::int64_t thread_id{};
    std::string board;
};

struct Reaction {
    std::string emoji;
    std::int64_t total{};
    std::int64_t telegram{};
};

struct PollOption {
    std::int64_t id{};
    std::string label;
    std::int64_t votes{};
};

struct Poll {
    std::string question;
    std::int64_t total{};
    std::vector<PollOption> options;
};

struct File {
    std::string sha256;
    std::string kind;  // image, video or audio
    std::string ext;
    std::int64_t size{};
    int width{};
    int height{};
    std::string thumb_ext;
    int thumb_width{};
    int thumb_height{};
    std::int64_t duration_ms{};
    std::string codec;
    bool has_audio{};
    std::string name;
    bool spoiler{};

    std::string SourceName() const { return sha256 + "." + ext; }
    std::string ThumbName() const { return thumb_ext.empty() ? std::string{} : sha256 + "." + thumb_ext; }
};

struct Post {
    std::int64_t id{};
    std::int64_t thread_id{};
    std::string board;
    std::string body;
    std::vector<std::int32_t> rolls;
    bool sage{};
    bool by_op{};
    std::string capcode;
    std::string author;
    std::string tripcode;
    std::string icon;
    std::string sticker_id;
    std::string source;  // web or telegram
    Time created_at{};

    std::vector<File> files;
    std::map<std::int64_t, Link> links;  // posts this one refers to, by number
    std::vector<Link> replies;
    bool reactions_enabled{};
    std::vector<Reaction> reactions;
    std::optional<Poll> poll;

    bool IsOp() const { return id == thread_id; }
};

// Carries only the posts that were asked for.
struct Thread {
    std::int64_t id{};
    std::string board;
    std::string subject;
    bool sticky{};
    bool locked{};
    std::optional<Time> archived_at;
    int post_count{};
    int file_count{};
    bool chat{};
    bool topic{};
    std::vector<Post> posts;

    int Replies() const { return std::max(0, post_count - 1); }
    int Omitted() const { return std::max(0, post_count - static_cast<int>(posts.size())); }
    int Pages(int size) const { return (Replies() + size - 1) / size; }
};

struct Card {
    Thread thread;
    std::string body;
    std::optional<File> cover;
};

struct Release {
    std::chrono::sys_days day{};
    std::optional<Time> at;
    std::string artist;
    std::string kind;
    std::string title;
    std::string track;
    std::string youtube;
    std::string spotify;
    std::string source_url;
    std::string cover;
    std::vector<std::int64_t> artist_ids;
};

struct ReleaseArtist {
    std::int64_t id{};
    std::string name;
};

// Zero means "not chosen".
struct ReleaseFilter {
    int year{};
    int month{};
    std::int64_t artist_id{};

    bool OneMonth() const { return year != 0 && month != 0; }
};

struct CalendarStatus {
    bool ready{};
    std::optional<Time> finished_at;
};

}  // namespace pabochan
