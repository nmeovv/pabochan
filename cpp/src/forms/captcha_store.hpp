#pragma once

#include <array>
#include <chrono>
#include <cstdint>
#include <mutex>
#include <string>
#include <unordered_map>

namespace pabochan {

// Captchas waiting for an answer, as in internal/captcha. Nothing checks answers here, because posting does not exist.
class CaptchaStore final {
public:
    // Remembers new random digits for ten minutes and returns their id.
    std::string Issue();

private:
    using Clock = std::chrono::steady_clock;

    struct Challenge {
        std::array<std::uint8_t, 6> digits{};
        Clock::time_point expires;
    };

    std::mutex mutex_;  // never held across a context switch
    std::unordered_map<std::string, Challenge> challenges_;
    Clock::time_point next_sweep_;
};

}  // namespace pabochan
