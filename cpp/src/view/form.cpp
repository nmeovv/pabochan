#include "view/form.hpp"

#include "view/html.hpp"
#include "view/icons.hpp"

namespace pabochan::view {
namespace {

constexpr int kMaxSubject = 100;
constexpr int kMaxBody = 5000;

void AppendAttach(std::string& out, Lang lang, const Form& form) {
    if (!form.files) return;
    const auto files = form.board.max_files;
    out.append("<label class=\"attach\"><span>");
    if (lang == Lang::kEn) {
        Put(out, "Files: up to ", files, ", max ", form.max_file_mb, " MB each");
    } else {
        Put(out, "Файлы: до ", files, ", каждый до ", form.max_file_mb, " МБ");
    }
    Put(out, "</span>" PABOCHAN_GLYPH("M12 5v14M5 12h14") "<input type=\"file\" name=\"files\" multiple accept=\"",
        "image/jpeg,image/png,image/gif,image/webp",
        form.audio_video ? ",video/mp4,video/webm,audio/mpeg,audio/ogg" : "", "\" data-max-files=\"", files,
        "\" data-max-file-mb=\"", form.max_file_mb, "\"></label>");
}

void AppendCaptcha(std::string& out, Lang lang, const Form& form) {
    const bool needed = !form.captcha_id.empty();
    Put(out, "<fieldset class=\"captcha\" data-captcha", needed ? "" : " hidden disabled", "><legend>",
        Text(lang, "Captcha"), "</legend> <img");
    if (needed) Put(out, " src=\"/captcha/", Esc{form.captcha_id}, ".png\"");
    Put(out, " width=\"220\" height=\"80\" alt=\"", Text(lang, "Digits from image"), "\" loading=\"lazy\"> <a");
    if (needed) Put(out, " href=\"/captcha/", Esc{form.captcha_id}, ".wav\"");
    Put(out, '>', Text(lang, "Listen"), "</a> <button type=\"button\" class=\"link\" hidden>", Text(lang, "New picture"),
        "</button> <input type=\"hidden\" name=\"captcha_id\" value=\"", Esc{form.captcha_id}, "\"> <label>",
        Text(lang, "Digits"),
        " <input name=\"captcha\" inputmode=\"numeric\" autocomplete=\"off\" maxlength=\"6\" required></label></fieldset>");
}

void AppendMarkupHint(std::string& out, Lang lang, const Form& form) {
    if (form.stickers) out.append("<input type=\"hidden\" name=\"sticker\" value=\"\"> ");
    Put(out, "<details class=\"hint\"><summary>", Text(lang, "Markup"), "</summary><p><code>", Text(lang, ">quote"),
        "</code> <code>&gt;&gt;123</code> <code>", Text(lang, "**bold**"), "</code> <code>", Text(lang, "*italic*"),
        "</code> <code>", Text(lang, "~~strike~~"), "</code> <code>", Text(lang, "||spoiler||"), "</code> <code>",
        Text(lang, "`code`"), "</code> <code>/roll 1-100</code> <code>/flip 50%</code> ");
    if (form.polls) Put(out, "<code>", Text(lang, "#poll Question | Option 1 | Option 2"), "</code>");
    out.append("</p></details>");
}

void AppendIdentity(std::string& out, Lang lang, const Form& form) {
    if (form.names) {
        Put(out, "<label>", Text(lang, "Name, with tripcode: name#password"),
            " <input name=\"name\" maxlength=\"100\" value=\"\" placeholder=\"", Text(lang, "Anonymous"),
            "\" autocomplete=\"off\"></label>");
    }
    if (form.icons) {
        Put(out, "<label>", Text(lang, "Icon"), " <select name=\"icon\"><option value=\"\">", Text(lang, "No icon"),
            "</option> ");
        for (const auto& icon : kIcons) Put(out, "<option value=\"", icon.slug, "\">", icon.label, "</option>");
        out.append("</select></label>");
    }
}

void AppendFileOptions(std::string& out, Lang lang, const Form& form) {
    if (form.files) {
        Put(out, "<label class=\"check\"><input type=\"checkbox\" name=\"spoiler\" value=\"1\"> ",
            Text(lang, "Hide under spoiler"), "</label> ");
    }
    if (form.url_uploads) {
        Put(out, "<div class=\"url-upload\"><label>", Text(lang, "Video from a link (TikTok, Shorts, X)"),
            " <input type=\"url\" name=\"video_url\" maxlength=\"500\" value=\"\" placeholder=\"https://...\" "
            "autocomplete=\"off\"></label> <label>",
            Text(lang, "Rotation"),
            " <select name=\"video_rotate\"><option value=\"0\" selected>0°</option> <option value=\"90\">90°</option> "
            "<option value=\"180\">180°</option> <option value=\"270\">270°</option></select></label></div>");
    }
    if (form.thread_id != 0) {
        Put(out, "<label class=\"check\"><input type=\"checkbox\" name=\"sage\" value=\"1\"> ",
            Text(lang, "Don't bump the thread (sage)"), "</label>");
    }
}

}  // namespace

void AppendPostForm(std::string& out, Lang lang, const Form& form) {
    const bool new_thread = form.thread_id == 0;
    Put(out, "<form class=\"post-form\" method=\"post\" action=\"/", Esc{form.board.slug}, '/');
    if (!new_thread) Put(out, form.thread_id);
    Put(out,
        "\" enctype=\"multipart/form-data\" data-form><p class=\"error\" role=\"alert\" hidden></p>"
        "<label class=\"hp\" aria-hidden=\"true\">Website<input name=\"website\" tabindex=\"-1\" autocomplete=\"off\">"
        "</label> <input type=\"hidden\" name=\"form_ts\" value=\"",
        Esc{form.stamp}, "\">");
    if (new_thread) {
        Put(out, "<label>", Text(lang, "Subject"), " <input name=\"subject\" required maxlength=\"", kMaxSubject,
            "\" value=\"\" autocomplete=\"off\"></label> ");
    }
    Put(out, "<label class=\"message\"><span>", Text(lang, "Comment"),
        "</span> <textarea name=\"body\" rows=\"4\" maxlength=\"", kMaxBody, "\" placeholder=\"", Text(lang, "Message"),
        "\">", Esc{form.body}, "</textarea></label>");
    AppendAttach(out, lang, form);
    AppendCaptcha(out, lang, form);
    Put(out, "<details class=\"extras\"><summary>", Text(lang, "Name, formatting"),
        " <span data-identity></span></summary>");
    AppendMarkupHint(out, lang, form);
    AppendIdentity(out, lang, form);
    AppendFileOptions(out, lang, form);
    out.append("</details> <button>");
    if (new_thread) {
        Put(out, Text(lang, "New thread"));
    } else {
        Put(out, "<span>", Text(lang, "Reply"), "</span>" PABOCHAN_GLYPH("M12 20V4m-7 7 7-7 7 7"));
    }
    out.append("</button></form>");
}

}  // namespace pabochan::view
