#include "web/whole_page.hpp"

#include <userver/crypto/random.hpp>
#include <userver/utils/encoding/hex.hpp>

namespace pabochan {
namespace {

constexpr std::size_t kRandomBytes = 32;

}  // namespace

FormMarkers::FormMarkers()
    : prefix{userver::utils::encoding::ToHex(userver::crypto::GenerateRandomBlock(kRandomBytes))},
      stamp{prefix + 's'},
      captcha_id{prefix + 'c'}
{}

Fragment SplitPage(const std::string& html, const FormMarkers& markers) {
    Fragment page;
    page.is_whole = true;
    page.html.reserve(html.size());
    std::size_t copied = 0;
    for (auto at = html.find(markers.prefix); at != std::string::npos; at = html.find(markers.prefix, copied)) {
        const bool is_stamp = html.compare(at, markers.stamp.size(), markers.stamp) == 0;
        page.html.append(html, copied, at - copied);
        page.slots.push_back({
            .offset = page.html.size(),
            .kind = is_stamp ? FormSlot::Kind::kStamp : FormSlot::Kind::kCaptchaId,
        });
        copied = at + markers.stamp.size();
    }
    page.html.append(html, copied);
    return page;
}

std::string FillPage(const Fragment& page, FormTokens& tokens) {
    std::string stamp;
    std::string captcha_id;
    std::size_t size = page.html.size();
    for (const auto& slot : page.slots) {
        const bool is_stamp = slot.kind == FormSlot::Kind::kStamp;
        auto& value = is_stamp ? stamp : captcha_id;
        if (value.empty()) value = is_stamp ? tokens.Stamp() : tokens.IssueCaptcha();
        size += value.size();
    }

    std::string html;
    html.reserve(size);
    std::size_t copied = 0;
    for (const auto& slot : page.slots) {
        html.append(page.html, copied, slot.offset - copied);
        html += slot.kind == FormSlot::Kind::kStamp ? stamp : captcha_id;
        copied = slot.offset;
    }
    html.append(page.html, copied);
    return html;
}

}  // namespace pabochan
