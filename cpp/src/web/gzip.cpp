#include "web/gzip.hpp"

#include <algorithm>
#include <array>
#include <memory>
#include <stdexcept>
#include <vector>

#include <libdeflate.h>

#include <userver/compiler/thread_local.hpp>
#include <userver/http/common_headers.hpp>
#include <userver/utils/text_light.hpp>

namespace pabochan {
namespace {

constexpr std::size_t kMinSize = 1024;
constexpr std::array<std::string_view, 5> kTypes{
    "text/html", "text/css", "text/javascript", "image/svg+xml", "application/json",
};

std::string_view Trim(std::string_view text) {
    const auto begin = text.find_first_not_of(" \t");
    if (begin == std::string_view::npos) return {};
    return text.substr(begin, text.find_last_not_of(" \t") - begin + 1);
}

std::string_view CutUntil(std::string_view& rest, char separator) {
    const auto end = std::min(rest.find(separator), rest.size());
    const auto part = rest.substr(0, end);
    rest.remove_prefix(std::min(end + 1, rest.size()));
    return Trim(part);
}

bool IsZeroQuality(std::string_view parameters) {
    while (!parameters.empty()) {
        auto value = CutUntil(parameters, ';');
        const auto name = CutUntil(value, '=');
        if (name != "q" && name != "Q") continue;
        return !value.empty() && value.find_first_not_of("0.") == std::string_view::npos;
    }
    return false;
}

bool AcceptsGzip(std::string_view accept_encoding) {
    while (!accept_encoding.empty()) {
        auto parameters = CutUntil(accept_encoding, ',');
        const auto coding = CutUntil(parameters, ';');
        if (userver::utils::text::ICaseStartsWith(coding, "gzip") && coding.size() == 4) {
            return !IsZeroQuality(parameters);
        }
    }
    return false;
}

// Keeps the compressor and the output buffer between responses of one thread.
class Compressor final {
public:
    std::string Compress(std::string_view data, int level) {
        if (!compressor_ || level_ != level) {
            compressor_.reset(libdeflate_alloc_compressor(level));
            if (!compressor_) throw std::runtime_error("cannot start gzip");
            level_ = level;
        }
        const auto bound = libdeflate_gzip_compress_bound(compressor_.get(), data.size());
        if (buffer_.size() < bound) buffer_.resize(bound);
        const auto size =
            libdeflate_gzip_compress(compressor_.get(), data.data(), data.size(), buffer_.data(), buffer_.size());
        if (size == 0) throw std::runtime_error("gzip failed");
        return {buffer_.data(), size};
    }

private:
    struct Free {
        void operator()(libdeflate_compressor* compressor) const noexcept { libdeflate_free_compressor(compressor); }
    };

    std::unique_ptr<libdeflate_compressor, Free> compressor_;
    int level_{};
    std::vector<char> buffer_;
};

userver::compiler::ThreadLocal local_compressor = [] { return Compressor{}; };

}  // namespace

bool ShouldGzip(const userver::server::http::HttpRequest& request, std::string_view content_type, std::size_t size) {
    if (size < kMinSize || request.GetMethod() == userver::server::http::HttpMethod::kHead) return false;
    const auto type = CutUntil(content_type, ';');
    return std::ranges::find(kTypes, type) != kTypes.end() &&
           AcceptsGzip(request.GetHeader(userver::http::headers::kAcceptEncoding));
}

std::string Gzip(std::string_view data, int level) {
    auto compressor = local_compressor.Use();
    return compressor->Compress(data, level);
}

}  // namespace pabochan
