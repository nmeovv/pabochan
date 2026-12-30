#pragma once

#include <cstdint>
#include <string>
#include <string_view>
#include <vector>

#include "model/model.hpp"

namespace pabochan {

// Port of internal/markup: the same nodes for the same text, including invalid UTF-8.
struct Node {
    enum class Kind { kText, kBreak, kQuote, kBold, kItalic, kStrike, kSpoiler, kCode, kCodeBlock, kUrl, kRef, kRoll, kFlip };
    Kind kind{};
    std::string text;
    std::int64_t id{};
    std::vector<Node> children;
};

std::vector<Node> ParseMarkup(std::string_view body);

// Port of view.Excerpt.
std::string Excerpt(std::string_view body, int limit);

// Appends text escaped exactly as html.EscapeString of Go does. Safe for quoted attributes too.
void AppendEscaped(std::string& out, std::string_view text);

// Port of body in internal/web/view/body.go: appends the HTML of the post text.
void AppendBody(std::string& out, const Post& post, Lang lang);

}  // namespace pabochan
