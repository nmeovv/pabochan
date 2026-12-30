#include "handlers/static_files.hpp"

#include <string>

#include <fmt/format.h>

#include <userver/http/common_headers.hpp>
#include <userver/server/http/http_response.hpp>

#include "assets/assets.hpp"
#include "web/gzip.hpp"
#include "web/ranges.hpp"
#include "web/responses.hpp"

namespace pabochan {
namespace {

namespace headers = userver::http::headers;
using userver::server::http::HttpRequest;
using userver::server::http::HttpStatus;

ByteRange RequestedRange(const HttpRequest& request, const Asset& asset) {
    const auto& if_range = request.GetHeader(headers::kIfRange);
    if (!if_range.empty() && if_range != asset.etag) return {};
    return ParseRange(request.GetHeader(headers::kRange), asset.body->size());
}

std::string RangeError(HttpRequest& request, ByteRange::Kind kind, std::size_t size) {
    auto& response = request.GetHttpResponse();
    response.SetStatus(HttpStatus::kRangeNotSatisfiable);
    response.SetHeader(headers::kContentType, std::string{kPlainText});
    if (kind == ByteRange::Kind::kInvalid) return "invalid range\n";
    response.SetHeader(headers::kContentRange, fmt::format("bytes */{}", size));
    return "invalid range: failed to overlap\n";
}

void Serve(HttpRequest& request, const Asset* asset, std::string cache_control) {
    auto& response = request.GetHttpResponse();
    if (!asset) {
        response.SetData(PlainNotFound(request));
        return;
    }

    const auto size = asset->body->size();
    const auto range = RequestedRange(request, *asset);
    const bool unchanged = MatchesETag(request.GetHeader(headers::kIfNoneMatch), asset->etag);
    if (!unchanged && (range.kind == ByteRange::Kind::kInvalid || range.kind == ByteRange::Kind::kOutside)) {
        response.SetData(RangeError(request, range.kind, size));
        return;
    }

    response.SetHeader(headers::kCacheControl, std::move(cache_control));
    response.SetHeader(headers::kContentType, asset->content_type);
    if (!asset->etag.empty()) response.SetHeader(headers::kETag, asset->etag);
    if (unchanged) {
        response.SetStatus(HttpStatus::kNotModified);
        return;
    }

    if (range.kind == ByteRange::Kind::kPart) {
        response.SetStatus(HttpStatus::kPartialContent);
        response.SetHeader(headers::kAcceptRanges, "bytes");
        response.SetHeader(
            headers::kContentRange,
            fmt::format("bytes {}-{}/{}", range.start, range.start + range.length - 1, size)
        );
        response.SetData(asset->body->substr(range.start, range.length));
        return;
    }

    // Ranges of a compressed answer would not match the ranges of the file.
    if (!ShouldGzip(request, asset->content_type, size)) response.SetHeader(headers::kAcceptRanges, "bytes");
    response.SetSharedData(asset->body);
}

}  // namespace

void StaticFiles::HandleMaybeStreamRequest(HttpRequest& request, userver::server::request::RequestContext&) const {
    Serve(request, FindStaticFile(request.GetPathArg("name")), "public, max-age=31536000, immutable");
}

void StaticIcons::HandleMaybeStreamRequest(HttpRequest& request, userver::server::request::RequestContext&) const {
    Serve(request, FindIcon(request.GetPathArg("name")), "public, max-age=86400");
}

}  // namespace pabochan
