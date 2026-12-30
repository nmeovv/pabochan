#pragma once

#include <userver/server/http/http_request.hpp>

#include "model/model.hpp"

namespace pabochan {

// What a page depends on besides its address. Staff does not exist in this version.
struct Visitor {
    Lang lang{};
    Theme theme{};
    bool framed{};
};

Visitor Identify(const userver::server::http::HttpRequest& request);

}  // namespace pabochan
