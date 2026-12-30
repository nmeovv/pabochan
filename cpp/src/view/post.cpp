#include "view/post.hpp"

#include <algorithm>
#include <utility>

#include "view/html.hpp"
#include "view/icons.hpp"
#include "view/layout.hpp"

namespace pabochan::view {

struct PostTexts {
    explicit PostTexts(Lang lang)
        : anonymous(Escaped(lang, "Anonymous")),
          op(Escaped(lang, "OP")),
          reply(Escaped(lang, "Reply")),
          add_reaction(Escaped(lang, "Add reaction")),
          click_again(Escaped(lang, "Click again to remove")),
          post_actions(Escaped(lang, "Post actions")),
          reactions(Escaped(lang, "Reactions")),
          web(Escaped(lang, "Web")),
          has_sound(Escaped(lang, "Has sound")),
          format(Escaped(lang, "Format")),
          open(Escaped(lang, "Open")),
          audio(Escaped(lang, "Audio")),
          spoiler(Escaped(lang, "Spoiler")),
          video(Escaped(lang, "Video")) {}

    std::string anonymous, op, reply, add_reaction, click_again, post_actions, reactions, web, has_sound, format, open,
        audio, spoiler, video;

private:
    static std::string Escaped(Lang lang, std::string_view english) {
        std::string out;
        AppendEscaped(out, Tr(lang, english));
        return out;
    }
};

const PostTexts& PostTextsFor(Lang lang) {
    static const PostTexts english{Lang::kEn};
    static const PostTexts russian{Lang::kRu};
    return lang == Lang::kEn ? english : russian;
}

namespace {

bool HasThumb(const File& file) { return !file.spoiler && !file.thumb_ext.empty(); }

// Reserve the rendered size before lazy thumbnails load.
std::pair<int, int> ThumbSize(const File& file) {
    constexpr int kMaxWidth = 240;
    constexpr int kMaxHeight = 200;
    std::int64_t width = file.thumb_width;
    std::int64_t height = file.thumb_height;
    if (height > kMaxHeight) {
        width = std::max<std::int64_t>(1, width * kMaxHeight / height);
        height = kMaxHeight;
    }
    if (width > kMaxWidth) {
        height = std::max<std::int64_t>(1, height * kMaxWidth / width);
        width = kMaxWidth;
    }
    return {static_cast<int>(width), static_cast<int>(height)};
}

void AppendSourceName(std::string& out, const File& file) { Put(out, Esc{file.sha256}, '.', Esc{file.ext}); }

void AppendFormat(std::string& out, const File& file) {
    std::string name = file.codec.empty() ? file.ext : file.codec;
    for (char& c : name) {
        if (c >= 'a' && c <= 'z') c = static_cast<char>(c - ('a' - 'A'));
    }
    AppendEscaped(out, name);
}

}  // namespace

std::size_t EstimatePost(const Post& post) {
    return 2200 + post.body.size() * 2 + post.files.size() * 3200 + post.replies.size() * 90 +
           post.reactions.size() * 140 + (post.poll ? 600 + post.poll->options.size() * 420 : 0);
}

PostWriter::PostWriter(const Context& context)
    : lang_(context.lang), texts_(PostTextsFor(context.lang)), clock_(context.zone) {
    AppendQueryEscaped(search_prefix_, context.origin);
    search_prefix_.append("%2Fmedia%2F");
}

void PostWriter::AppendHeader(std::string& out, const Post& post) {
    out.append("<header>");
    if (const auto* icon = FindIcon(post.icon)) {
        Put(out, "<img class=\"post-icon\" src=\"/static/icons/", icon->slug, ".png\" width=\"20\" height=\"20\" alt=\"",
            icon->label, "\" title=\"", icon->label, "\" loading=\"lazy\" decoding=\"async\"> ");
    }
    if (!post.author.empty()) {
        Put(out, "<b class=\"author\">", Esc{post.author}, "</b> ");
    } else {
        Put(out, "<span class=\"author\">", texts_.anonymous, "</span> ");
    }
    if (!post.tripcode.empty()) Put(out, "<span class=\"tripcode\">", Esc{post.tripcode}, "</span> ");
    if (post.by_op) Put(out, "<span class=\"tag\">", texts_.op, "</span> ");
    if (!post.capcode.empty()) Put(out, "<span class=\"tag capcode\">", Text(lang_, post.capcode), "</span> ");
    if (post.source == "telegram") AppendTelegramIcon(out, "Telegram");
    if (post.sage) out.append("<span class=\"tag\">sage</span>");
    clock_.AppendStamp(out, lang_, post.created_at);
    Put(out, "<a class=\"number\" href=\"/", Esc{post.board}, '/', post.thread_id, "?post=", post.id, "#p", post.id,
        "\">#", post.id, "</a> <a class=\"answer\" href=\"/", Esc{post.board}, '/', post.thread_id, "?reply=", post.id,
        "#reply\" rel=\"nofollow\" data-quote=\"", post.id, "\" aria-label=\"", texts_.reply, ' ', post.id,
        "\">" PABOCHAN_GLYPH("M10 5 3 12l7 7v-4c5 0 8 0 11 4 0-7-3-10-11-10z") "<span>", texts_.reply, "</span></a> ");
    if (post.reactions_enabled) {
        Put(out, "<a class=\"react\" href=\"/posts/", post.id, "#react\" rel=\"nofollow\" aria-label=\"",
            texts_.add_reaction, "\" title=\"", texts_.click_again,
            "\">" PABOCHAN_GLYPH("M21 13a9 9 0 1 1-10-10M8 14q4 5 8 0M9 10h.1m5.9 0h.1M19 2v6m-3-3h6") "</a> ");
    }
    Put(out, "<a class=\"actions\" href=\"/posts/", post.id, "\" rel=\"nofollow\" aria-label=\"", texts_.post_actions,
        ' ', post.id, "\">" PABOCHAN_GLYPH("M7 5l12 7-12 7z") "</a></header>");
}

void PostWriter::Append(std::string& out, const Post& post, bool first) {
    Put(out, "<section class=\"post", post.IsOp() ? " op" : "", "\" id=\"p", post.id, "\"><div class=\"post-content\">");
    AppendHeader(out, post);
    if (!post.files.empty()) {
        out.append("<div class=\"files\">");
        bool wanted = first;
        for (const auto& file : post.files) {
            const bool priority = wanted && file.kind != "audio" && HasThumb(file);
            if (priority) wanted = false;
            out.push_back(' ');
            AppendFile(out, file, priority);
        }
        out.append("</div>");
    }
    if (!post.sticker_id.empty()) {
        Put(out, "<div class=\"post-sticker\"><img src=\"/sticker/", Esc{post.sticker_id},
            ".webp\" width=\"144\" height=\"144\" alt=\"\" loading=\"lazy\" decoding=\"async\"></div>");
    }
    if (!post.body.empty()) {
        out.append("<div class=\"body\">");
        AppendBody(out, post, lang_);
        out.append("</div>");
    }
    if (post.poll) AppendPoll(out, post);
    out.append("<footer class=\"replies\">");
    for (const auto& reply : post.replies) {
        Put(out, "<a class=\"ref\" data-ref=\"", reply.post_id, "\" href=\"");
        AppendLinkPath(out, reply);
        Put(out, "\">&gt;&gt;", reply.post_id, "</a>");
    }
    out.append("</footer>");
    if (post.reactions_enabled) AppendReactions(out, post);
    out.append("</div></section>");
}

void PostWriter::AppendPoll(std::string& out, const Post& post) const {
    const auto& poll = *post.poll;
    Put(out, "<form class=\"poll\" action=\"/posts/", post.id, "/poll\" method=\"post\" aria-label=\"",
        Text(lang_, "Poll"), "\"><p class=\"poll-question\">", Esc{poll.question},
        "</p><div class=\"poll-options\" aria-live=\"polite\">");
    for (const auto& option : poll.options) {
        Put(out, "<button class=\"poll-option\" name=\"option\" value=\"", option.id,
            "\"><span class=\"poll-row\"><span class=\"poll-label\">", Esc{option.label},
            "</span> <span class=\"poll-stat\">", option.votes, " (", PollPercent(option.votes, poll.total),
            "%)</span></span> <progress class=\"poll-bar\" value=\"", option.votes, "\" max=\"",
            std::max<std::int64_t>(1, poll.total), "\"></progress></button>");
    }
    Put(out, "</div><p class=\"poll-total\">", Esc{Plural(lang_, poll.total, "vote")},
        "</p><small role=\"alert\" hidden></small></form>");
}

void PostWriter::AppendReactions(std::string& out, const Post& post) const {
    Put(out, "<form class=\"reactions\" action=\"/posts/", post.id, "/react\" method=\"post\" aria-label=\"",
        texts_.reactions, "\"><div class=\"totals\" aria-live=\"polite\">");
    for (const auto& reaction : post.reactions) {
        Put(out, "<button name=\"emoji\" value=\"", Esc{reaction.emoji}, '"', CanReact(reaction.emoji) ? "" : " disabled",
            " title=\"", texts_.web, ' ', reaction.total - reaction.telegram, " · Telegram ", reaction.telegram, "\">",
            Esc{reaction.emoji}, ' ', reaction.total, "</button>");
    }
    out.append("</div><small role=\"alert\" hidden></small></form>");
}

void PostWriter::AppendFile(std::string& out, const File& file, bool priority) const {
    const bool audio = file.kind == "audio";
    out.append("<figure><figcaption><a href=\"/media/");
    AppendSourceName(out, file);
    Put(out, "\" download=\"", Esc{file.name}, "\" title=\"", Esc{file.name}, "\">", Esc{file.name}, "</a> ");
    if (file.kind == "image") {
        Put(out, "<span class=\"image-search\"><a href=\"https://lens.google.com/uploadbyurl?url=", search_prefix_);
        AppendQueryEscaped(out, file.sha256);
        out.push_back('.');
        AppendQueryEscaped(out, file.ext);
        out.append("\" target=\"_blank\" rel=\"noopener noreferrer\">Google</a> <a href=\"/media/yandex/");
        AppendSourceName(out, file);
        out.append("\" target=\"_blank\" rel=\"nofollow noopener noreferrer\">Yandex</a></span> ");
    }
    out.append("<span class=\"facts\">");
    if (file.has_audio || audio) {
        Put(out, "<span role=\"img\" aria-label=\"", texts_.has_sound, "\" title=\"", texts_.has_sound,
            "\">" PABOCHAN_GLYPH(
                "M9 18V5l11-2v13M9 18a3 3 0 1 1-6 0 3 3 0 0 1 6 0M20 16a3 3 0 1 1-6 0 3 3 0 0 1 6 0") "</span> ");
    }
    if (file.duration_ms > 0) {
        Put(out, "<span>", file.kind == "video" ? PABOCHAN_GLYPH("M3 5h18v14H3zM8 5v14M16 5v14M3 12h18") " " : "");
        AppendFileLength(out, file.duration_ms);
        out.append("</span> ");
    }
    out.append("<span>" PABOCHAN_GLYPH("M6 2h8l5 5v15H6zM14 2v5h5") " ");
    AppendFileSize(out, lang_, file.size);
    out.append("</span> ");
    if (file.width > 0) {
        Put(out, "<span>" PABOCHAN_GLYPH("M4 10V4h6M20 14v6h-6M4 4l16 16") " ", file.width, "×", file.height, "</span> ");
    }
    Put(out, "<span title=\"", texts_.format,
        "\">" PABOCHAN_GLYPH(
            "M12 2l9 5v10l-9 5-9-5V7zM12 8.500a3.500 3.500 0 1 0 0 7 3.500 3.500 0 0 0 0-7") " ");
    AppendFormat(out, file);
    out.append("</span></span></figcaption>");
    if (audio) {
        out.append("<audio controls preload=\"none\" src=\"/media/");
        AppendSourceName(out, file);
        out.append("\"></audio>");
    } else {
        out.append("<a href=\"/media/");
        AppendSourceName(out, file);
        Put(out, "\" aria-label=\"", texts_.open, ' ', Esc{file.name}, "\" target=\"_blank\" data-expand=\"",
            Esc{file.kind}, "\" data-width=\"", file.width, "\" data-height=\"", file.height, "\">");
        AppendThumb(out, lang_, file, priority, priority);
        out.append("</a>");
    }
    out.append("</figure>");
}

void AppendThumb(std::string& out, Lang lang, const File& file, bool eager, bool priority) {
    const auto& texts = PostTextsFor(lang);
    if (!HasThumb(file)) {
        Put(out, "<span class=\"cover\">", file.kind == "audio" ? texts.audio : texts.spoiler, "</span> ");
    } else {
        Put(out, "<img src=\"/thumb/", Esc{file.sha256}, '.', Esc{file.thumb_ext}, '"');
        const auto [width, height] = ThumbSize(file);
        if (width > 0 && height > 0) Put(out, " width=\"", width, "\" height=\"", height, '"');
        Put(out, " alt=\"\"", eager ? "" : " loading=\"lazy\"", priority ? " fetchpriority=\"high\"" : "",
            " decoding=\"async\"> ");
    }
    if (file.kind == "video") {
        Put(out, "<span class=\"play\" role=\"img\" aria-label=\"", texts.video,
            "\">" PABOCHAN_GLYPH("M7 4l13 8-13 8z") "</span>");
    }
}

}  // namespace pabochan::view
