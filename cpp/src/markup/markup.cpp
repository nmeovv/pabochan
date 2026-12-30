#include "markup/markup.hpp"

#include <array>
#include <charconv>

#include "i18n/i18n.hpp"
#include "markup/parser.hpp"

namespace pabochan {
namespace {

using Kind = Node::Kind;

void AppendNumber(std::string& out, std::int64_t value) {
    char digits[20];
    const auto result = std::to_chars(digits, digits + sizeof(digits), value);
    out.append(digits, result.ptr);
}

class TreeSink {
public:
    explicit TreeSink(std::vector<Node>& root) { levels_[0] = &root; }

    void Leaf(Kind kind, std::string_view text, std::int64_t id) {
        levels_[depth_]->push_back({kind, std::string{text}, id, {}});
    }
    void Open(Kind kind) {
        auto& level = *levels_[depth_];
        level.push_back({kind, {}, 0, {}});
        levels_[++depth_] = &level.back().children;
    }
    void Close(Kind) { --depth_; }

private:
    // The root, a quote and the five marks.
    std::array<std::vector<Node>*, 7> levels_{};
    std::size_t depth_{};
};

class PlainSink {
public:
    explicit PlainSink(std::string& out) : out_(out) {}

    void Leaf(Kind kind, std::string_view text, std::int64_t id) {
        if (kind == Kind::kBreak) {
            out_ += ' ';
        } else if (kind == Kind::kRef) {
            out_ += ">>";
            AppendNumber(out_, id);
        } else {
            out_ += text;
        }
    }
    void Open(Kind) {}
    void Close(Kind) {}

private:
    std::string& out_;
};

class HtmlSink {
public:
    HtmlSink(std::string& out, const Post& post, Lang lang) : out_(out), post_(post), lang_(lang) {}

    void Leaf(Kind kind, std::string_view text, std::int64_t id) {
        switch (kind) {
            case Kind::kBreak:
                out_ += "<br>";
                break;
            case Kind::kCode:
                out_ += "<code>";
                AppendEscaped(out_, text);
                out_ += "</code>";
                break;
            case Kind::kCodeBlock:
                out_ += "<pre><code>";
                AppendEscaped(out_, text);
                out_ += "</code></pre>";
                break;
            case Kind::kUrl:
                Url(text);
                break;
            case Kind::kRef:
                Ref(id);
                break;
            case Kind::kRoll:
            case Kind::kFlip:
                Dice(kind, text, static_cast<std::size_t>(id));
                break;
            default:
                AppendEscaped(out_, text);
        }
    }

    void Open(Kind kind) {
        switch (kind) {
            case Kind::kBold: out_ += "<strong>"; break;
            case Kind::kItalic: out_ += "<em>"; break;
            case Kind::kStrike: out_ += "<s>"; break;
            case Kind::kQuote: out_ += R"(<span class="quote">)"; break;
            case Kind::kSpoiler: out_ += R"(<span class="spoiler" tabindex="0">)"; break;
            default: break;
        }
    }

    void Close(Kind kind) {
        switch (kind) {
            case Kind::kBold: out_ += "</strong>"; break;
            case Kind::kItalic: out_ += "</em>"; break;
            case Kind::kStrike: out_ += "</s>"; break;
            case Kind::kQuote:
            case Kind::kSpoiler: out_ += "</span>"; break;
            default: break;
        }
    }

private:
    void Url(std::string_view link) {
        out_ += "<a";
        if (const Media media = MediaPreview(link); !media.kind.empty()) {
            out_ += R"( data-media=")";
            out_ += media.kind;
            out_ += '/';
            out_ += media.id;
            out_ += '"';
        }
        out_ += R"( href=")";
        AppendEscaped(out_, link);
        out_ += R"(" rel="nofollow ugc noopener noreferrer" target="_blank">)";
        AppendEscaped(out_, link);
        out_ += "</a>";
    }

    void Ref(std::int64_t id) {
        const auto found = post_.links.find(id);
        if (found == post_.links.end()) {
            out_ += R"(<span class="ref-dead">&gt;&gt;)";
            AppendNumber(out_, id);
            out_ += "</span>";
            return;
        }
        const Link& link = found->second;
        out_ += R"(<a class="ref" data-ref=")";
        AppendNumber(out_, id);
        out_ += R"(" href="/)";
        AppendEscaped(out_, link.board);
        out_ += '/';
        AppendNumber(out_, link.thread_id);
        out_ += "?post=";
        AppendNumber(out_, link.post_id);
        out_ += "#p";
        AppendNumber(out_, link.post_id);
        out_ += R"(">&gt;&gt;)";
        AppendNumber(out_, id);
        if (link.thread_id != post_.thread_id) {
            out_ += " →";
        } else if (id == post_.thread_id) {
            out_ += " (";
            out_ += Tr(lang_, "OP");
            out_ += ')';
        }
        out_ += "</a>";
    }

    void Dice(Kind kind, std::string_view spec, std::size_t index) {
        if (index >= post_.rolls.size()) {
            AppendEscaped(out_, spec);
            return;
        }
        const auto result = post_.rolls[index];
        out_ += R"(<span class="dice">)";
        AppendEscaped(out_, spec);
        out_ += ": <b>";
        if (kind == Kind::kFlip) {
            out_ += Tr(lang_, result == 1 ? "hit" : "miss");
        } else {
            AppendNumber(out_, result);
        }
        out_ += "</b></span>";
    }

    std::string& out_;
    const Post& post_;
    Lang lang_;
};

std::string_view Entity(char c) {
    switch (c) {
        case '&': return "&amp;";
        case '\'': return "&#39;";
        case '<': return "&lt;";
        case '>': return "&gt;";
        case '"': return "&#34;";
        default: return {};
    }
}

}  // namespace

std::vector<Node> ParseMarkup(std::string_view body) {
    std::vector<Node> nodes;
    TreeSink sink{nodes};
    MarkupParser{sink}.Parse(body);
    return nodes;
}

std::string Excerpt(std::string_view body, int limit) {
    std::string plain;
    PlainSink sink{plain};
    MarkupParser{sink}.Parse(body);

    const auto text = utf8::TrimSpace(plain);
    for (std::size_t i = 0; i < text.size(); i += utf8::DecodeFirst(text.substr(i)).size) {
        if (limit-- == 0) return std::string{utf8::TrimSpace(text.substr(0, i))} + "…";
    }
    return std::string{text};
}

void AppendEscaped(std::string& out, std::string_view text) {
    std::size_t start = 0;
    for (std::size_t i = 0; i < text.size(); ++i) {
        const auto entity = Entity(text[i]);
        if (entity.empty()) continue;
        out.append(text, start, i - start);
        out += entity;
        start = i + 1;
    }
    out.append(text, start);
}

void AppendBody(std::string& out, const Post& post, Lang lang) {
    std::string_view text = post.body;
    if (post.board == "rooms" && text == kSharedRoomText) text = Tr(lang, text);
    HtmlSink sink{out, post, lang};
    MarkupParser{sink}.Parse(text);
}

}  // namespace pabochan
