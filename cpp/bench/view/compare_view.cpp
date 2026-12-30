// Renders the cases written by fixtures_test.go with the C++ view and compares the HTML byte by byte.

#include <algorithm>
#include <cstring>
#include <fstream>
#include <iostream>
#include <map>
#include <stdexcept>
#include <utility>

#include "view/view.hpp"

namespace {

using namespace pabochan;

class Reader {
public:
    explicit Reader(std::string data) : data_(std::move(data)) {}

    bool Done() const { return at_ == data_.size(); }

    void Skip(std::int64_t size) { Take(static_cast<std::size_t>(size)); }

    std::int64_t Num() {
        std::int64_t n{};
        std::memcpy(&n, Take(sizeof n).data(), sizeof n);
        return n;
    }
    int Int() { return static_cast<int>(Num()); }
    bool Flag() { return Num() != 0; }
    std::string Text() { return std::string(Take(static_cast<std::size_t>(Num()))); }
    Time At() { return Time{std::chrono::microseconds{Num()}}; }
    std::chrono::sys_days Day() { return std::chrono::sys_days{std::chrono::days{Num()}}; }
    std::optional<Time> MaybeTime() { return Flag() ? std::optional{At()} : std::nullopt; }

    template <typename Read>
    auto List(Read read) {
        std::vector<decltype(read())> out;
        for (auto left = Num(); left > 0; --left) out.push_back(read());
        return out;
    }

    // Braced lists are evaluated from left to right, so the order of the fields is the order of the file.
    Board ReadBoard() { return {Text(), Text(), Text(), Text(), Int(), Flag(), Flag(), Flag()}; }
    Link ReadLink() { return {Num(), Num(), Text()}; }
    File ReadFile() {
        return {Text(), Text(), Text(), Num(), Int(), Int(), Text(), Int(), Int(), Num(), Text(), Flag(), Text(), Flag()};
    }

    Post ReadPost() {
        Post p;
        p.id = Num();
        p.thread_id = Num();
        p.board = Text();
        p.body = Text();
        p.rolls = List([&] { return static_cast<std::int32_t>(Num()); });
        p.sage = Flag();
        p.by_op = Flag();
        for (auto* field : {&p.capcode, &p.author, &p.tripcode, &p.icon, &p.sticker_id, &p.source}) *field = Text();
        p.created_at = At();
        p.files = List([&] { return ReadFile(); });
        for (auto left = Num(); left > 0; --left) {
            const auto id = Num();
            p.links[id] = ReadLink();
        }
        p.replies = List([&] { return ReadLink(); });
        p.reactions_enabled = Flag();
        p.reactions = List([&] { return Reaction{Text(), Num(), Num()}; });
        if (Flag()) {
            p.poll = Poll{Text(), Num(), List([&] { return PollOption{Num(), Text(), Num()}; })};
        }
        return p;
    }

    Thread ReadThread() {
        return {Num(), Text(), Text(), Flag(), Flag(), MaybeTime(), Int(), Int(), Flag(), Flag(), List([&] { return ReadPost(); })};
    }

    Release ReadRelease() {
        return {Day(), MaybeTime(), Text(), Text(), Text(), Text(), Text(), Text(), Text(), Text(), List([&] { return Num(); })};
    }

    std::optional<view::Form> ReadForm() {
        if (!Flag()) return std::nullopt;
        return view::Form{ReadBoard(), Num(), Text(), Flag(), Flag(), Flag(), Flag(), Flag(), Flag(), Flag(), Int(), Text(), Text()};
    }

private:
    std::string_view Take(std::size_t size) {
        if (size > data_.size() - at_) throw std::runtime_error("the file with cases is cut");
        const auto part = std::string_view(data_).substr(at_, size);
        at_ += size;
        return part;
    }

    std::string data_;
    std::size_t at_{};
};

struct PageData {
    std::string theme, name, css, js, icon;
    std::vector<Board> boards;
    view::Page page;

    PageData(Reader& in, const view::Context& context) {
        for (auto* field : {&theme, &name, &css, &js, &icon, &page.title, &page.description, &page.image, &page.accent, &page.current}) {
            *field = in.Text();
        }
        boards = in.List([&] { return in.ReadBoard(); });
        page.context = context;
        page.theme = theme == "light" ? Theme::kLight : theme == "dark" ? Theme::kDark : Theme::kNone;
        page.site_name = name;
        page.css = css;
        page.js = js;
        page.icon = icon;
        page.boards = &boards;
        page.thread_id = in.Num();
        for (auto* flag : {&page.players, &page.youtube_nocookie, &page.search, &page.chat_feed, &page.releases, &page.live,
                           &page.reactions, &page.rooms, &page.framed}) {
            *flag = in.Flag();
        }
    }
    PageData(const PageData&) = delete;
};

std::string Render(Reader& in, const std::string& kind, const view::Context& context) {
    if (kind == "posts") {
        const auto thread = in.ReadThread();
        const auto number = in.Int();
        return view::Posts(context, thread, number, in.Int());
    }
    if (kind == "previews") return view::Previews(context, in.List([&] { return in.ReadThread(); }));
    if (kind == "cards") {
        const auto cards = in.List([&] {
            return Card{in.ReadThread(), in.Text(), in.Flag() ? std::optional{in.ReadFile()} : std::nullopt};
        });
        const auto boards = in.List([&] { return in.ReadBoard(); });
        return view::Cards(context, cards, boards, in.Flag());
    }
    if (kind == "release-cards") {
        const auto found = in.List([&] { return in.ReadRelease(); });
        const auto today = in.Day();
        return view::ReleaseCards(context, found, today, in.Flag());
    }
    if (kind == "release-list") {
        const ReleaseFilter filter{in.Int(), in.Int(), in.Num()};
        const auto years = in.List([&] { return in.Int(); });
        const auto artists = in.List([&] { return ReleaseArtist{in.Num(), in.Text()}; });
        const auto found = in.List([&] { return in.ReadRelease(); });
        return view::ReleaseList(context, filter, years, artists, found, in.Day());
    }
    const PageData data{in, context};
    if (kind == "home") {
        const auto latest = in.Text();
        const auto upcoming = in.Flag() ? std::optional{in.Text()} : std::nullopt;
        return view::HomePage(data.page, latest, upcoming ? std::optional<std::string_view>{*upcoming} : std::nullopt);
    }
    if (kind == "message") {
        const auto heading = in.Text();
        return view::MessagePage(data.page, heading, in.Text());
    }
    if (kind == "board") {
        const auto board = in.ReadBoard();
        const auto number = in.Int();
        const auto total = in.Int();
        const auto threads = in.Text();
        const auto form = in.ReadForm();
        return view::BoardPage(data.page, board, number, total, threads, form ? &*form : nullptr);
    }
    if (kind == "thread") {
        const auto board = in.ReadBoard();
        const auto thread = in.ReadThread();
        const view::Pager pager{in.Int(), in.Int()};
        const auto posts = in.Text();
        const auto form = in.ReadForm();
        const auto live = in.Flag();
        if (in.Text() != view::PageTitle(thread)) throw std::runtime_error("PageTitle differs");
        return view::ThreadPage(data.page, board, thread, pager, posts, form ? &*form : nullptr, live);
    }
    if (kind == "releases") {
        const CalendarStatus status{in.Flag(), in.MaybeTime()};
        return view::ReleasesPage(data.page, status, in.Text());
    }
    throw std::runtime_error("unknown kind " + kind);
}

std::string Around(const std::string& text, std::size_t at) {
    const auto from = at > 80 ? at - 80 : 0;
    return text.substr(from, 200);
}

}  // namespace

int main(int argc, char** argv) {
    if (argc != 2 && argc != 3) {
        std::cerr << "usage: compare_view CASES [STEP]   (STEP 17 checks every 17th case)\n";
        return 2;
    }
    std::ifstream file(argv[1], std::ios::binary | std::ios::ate);
    if (!file) {
        std::cerr << "cannot open " << argv[1] << '\n';
        return 2;
    }
    // One read: an iterator over the stream takes minutes with sanitizers.
    std::string cases(static_cast<std::size_t>(file.tellg()), '\0');
    file.seekg(0);
    file.read(cases.data(), static_cast<std::streamsize>(cases.size()));
    Reader in{std::move(cases)};
    std::map<std::string, std::pair<int, int>> kinds;  // total and different
    int shown = 0;
    const int step = argc == 3 ? std::max(1, std::stoi(argv[2])) : 1;
    int left = 1;
    while (!in.Done()) {
        const auto size = in.Num();
        if (--left > 0) {
            in.Skip(size);
            continue;
        }
        left = step;
        const auto name = in.Text();
        const auto kind = in.Text();
        const auto lang = in.Text() == "ru" ? Lang::kRu : Lang::kEn;
        const auto zone = in.Text();
        const auto origin = in.Text();
        const auto got = Render(in, kind, {lang, std::chrono::locate_zone(zone), origin});
        const auto want = in.Text();
        auto& [total, different] = kinds[kind];
        ++total;
        if (got == want) continue;
        ++different;
        if (++shown > 10) continue;
        const auto at = static_cast<std::size_t>(std::mismatch(got.begin(), got.end(), want.begin(), want.end()).first - got.begin());
        std::cout << "DIFF " << name << " (" << kind << ", " << zone << ") at byte " << at << "\n  go:  " << Around(want, at)
                  << "\n  c++: " << Around(got, at) << '\n';
    }
    int bad = 0;
    int all = 0;
    for (const auto& [kind, counts] : kinds) {
        std::cout << kind << ": " << counts.first << " cases, " << counts.second << " different\n";
        all += counts.first;
        bad += counts.second;
    }
    std::cout << "total: " << all << " cases, " << bad << " different\n";
    return bad != 0 || all == 0;
}
