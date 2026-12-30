#pragma once

#include <stdexcept>

namespace pabochan {

// The page, thread or board does not exist, or the visitor may not know that it does.
struct NotFoundError final : std::runtime_error {
    NotFoundError() : std::runtime_error("not found") {}
};

}  // namespace pabochan
