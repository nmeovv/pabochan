#pragma once

#include <cstddef>
#include <string>
#include <string_view>

#include <userver/server/http/http_request.hpp>

namespace pabochan {

// Whether a complete body of this type and size goes out compressed as the answer to the request.
bool ShouldGzip(const userver::server::http::HttpRequest& request, std::string_view content_type, std::size_t size);

std::string Gzip(std::string_view data, int level);

}  // namespace pabochan
