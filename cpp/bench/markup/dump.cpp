// Prints the same lines as dump_test.go for the inputs it wrote. Usage: dump cases|i18n|time [max cases] < file.in > file.cpp.txt
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <iostream>
#include <iterator>
#include <sstream>
#include <string>
#include <string_view>
#include <vector>

#include "i18n/i18n.hpp"
#include "markup/markup.hpp"

using namespace pabochan;

namespace {

void Print(std::string_view s) {
    static std::string line;
    line.clear();
    for (const unsigned char c : s) {
        if (c >= ' ' && c < 0x7F && c != '\\') {
            line += static_cast<char>(c);
        } else {
            constexpr char kHex[] = "0123456789abcdef";
            line += {'\\', kHex[c >> 4], kHex[c & 15]};
        }
    }
    line += '\n';
    std::fwrite(line.data(), 1, line.size(), stdout);
}

void Tree(std::string& out, const std::vector<Node>& nodes) {
    for (const auto& n : nodes) {
        out += '(' + std::to_string(static_cast<int>(n.kind)) + ' ' + std::to_string(n.id) + ' ' + std::to_string(n.text.size()) + ':' + n.text;
        Tree(out, n.children);
        out += ')';
    }
}

std::vector<std::string> ReadFields(std::size_t max) {
    const std::string data{std::istreambuf_iterator<char>{std::cin}, {}};
    std::vector<std::string> fields;
    for (std::size_t i = 0; i < data.size() && fields.size() < max;) {
        std::uint32_t size = 0;
        for (int shift = 0; shift < 32; shift += 8) size |= std::uint32_t{static_cast<unsigned char>(data.at(i++))} << shift;
        fields.push_back(data.substr(i, size));
        i += size;
    }
    return fields;
}

Post ReadPost(const std::string* fields) {
    Post post;
    post.board = fields[0];
    post.thread_id = std::stoll(fields[1]);
    post.body = fields[2];
    std::istringstream rolls{fields[3]};
    for (std::int32_t roll; rolls >> roll;) post.rolls.push_back(roll);
    std::istringstream links{fields[4]};
    for (Link link; links >> link.post_id >> link.thread_id >> link.board;) post.links[link.post_id] = link;
    return post;
}

void Measure(const std::vector<Post>& posts) {
    std::string html;
    std::size_t bytes = 0;
    constexpr int kRounds = 200;
    const auto start = std::chrono::steady_clock::now();
    for (int i = 0; i < kRounds; ++i) {
        html.clear();
        for (const auto& post : posts) AppendBody(html, post, Lang::kRu);
        bytes += html.size();
    }
    const std::chrono::duration<double, std::nano> took = std::chrono::steady_clock::now() - start;
    std::printf("%.0f ns per body, %zu bytes per round\n", took.count() / kRounds / static_cast<double>(posts.size()), bytes / kRounds);
}

}  // namespace

int main(int argc, char** argv) {
    const std::string_view mode = argc > 1 ? argv[1] : "";
    const auto fields = ReadFields(argc > 2 ? std::stoul(argv[2]) * 5 : std::string::npos);
    if (mode == "i18n") {
        for (const auto& text : fields) {
            for (const auto lang : {Lang::kEn, Lang::kRu}) Print(Tr(lang, text));
        }
        for (const char* one : {"minute", "hour", "reply", "report", "vote", "", "unknown"}) {
            for (int n = -130; n <= 1300; ++n) {
                for (const auto lang : {Lang::kEn, Lang::kRu}) Print(Plural(lang, n, one));
            }
        }
        return 0;
    }
    std::vector<Post> posts;
    for (std::size_t i = 0; i + 5 <= fields.size(); i += 5) posts.push_back(ReadPost(&fields[i]));
    if (mode == "time") {
        Measure(posts);
        return 0;
    }
    std::string out;
    for (const auto& post : posts) {
        out.clear();
        Tree(out, ParseMarkup(post.body));
        Print(out);
        for (const auto lang : {Lang::kEn, Lang::kRu}) {
            out.clear();
            AppendBody(out, post, lang);
            Print(out);
        }
        for (const int limit : {-1, 0, 1, 7, 60, 200}) Print(Excerpt(post.body, limit));
    }
}
