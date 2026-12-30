#include "forms/captcha_store.hpp"

#include <string_view>

#include <userver/crypto/random.hpp>
#include <userver/utils/span.hpp>

namespace pabochan {
namespace {

constexpr std::chrono::minutes kLifetime{10};
constexpr std::chrono::minutes kSweepInterval{1};

// The format of dchest/captcha.
constexpr std::size_t kIdLength = 20;
constexpr std::string_view kIdChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789";

// Fills the range with random numbers below the limit.
template <typename Range>
void FillRandom(Range& out, unsigned limit) {
    const unsigned usable = 256 - 256 % limit;  // larger bytes would make small numbers more likely
    std::array<std::uint8_t, 32> bytes{};
    auto next = out.begin();
    while (true) {
        userver::crypto::GenerateRandomBlock(userver::utils::span{bytes});
        for (const unsigned byte : bytes) {
            if (byte >= usable) continue;
            *next = static_cast<typename Range::value_type>(byte % limit);
            if (++next == out.end()) return;
        }
    }
}

}  // namespace

std::string CaptchaStore::Issue() {
    std::string id(kIdLength, '\0');
    FillRandom(id, kIdChars.size());
    for (auto& c : id) c = kIdChars[static_cast<std::size_t>(c)];
    Challenge challenge;
    FillRandom(challenge.digits, 10);

    const auto now = Clock::now();
    challenge.expires = now + kLifetime;
    const std::lock_guard lock{mutex_};
    if (now >= next_sweep_) {
        std::erase_if(challenges_, [now](const auto& item) { return now >= item.second.expires; });
        next_sweep_ = now + kSweepInterval;
    }
    challenges_.insert_or_assign(id, challenge);
    return id;
}

}  // namespace pabochan
