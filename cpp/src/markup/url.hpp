#pragma once

#include <string>
#include <string_view>

namespace pabochan {

// Whether url.Parse of Go accepts the link and finds a host. The link must start with http:// or https://.
bool IsValidLink(std::string_view link);

struct Media {
    std::string_view kind;
    std::string id;
};

// Port of MediaPreview in internal/board/preview.go for links that passed IsValidLink. An empty kind means no player.
Media MediaPreview(std::string_view link);

}  // namespace pabochan
