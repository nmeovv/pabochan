#pragma once

#include <string>
#include <string_view>
#include <vector>

#include <userver/storages/postgres/postgres_fwd.hpp>
#include <userver/storages/postgres/result_set.hpp>

#include "model/model.hpp"
#include "store/row_reader.hpp"
#include "store/settings.hpp"

namespace pabochan {

inline constexpr std::string_view kFileColumns =
    "f.id, f.sha256, f.kind, f.ext, f.size, f.width, f.height, f.thumb_ext, f.thumb_width, f.thumb_height, "
    "f.duration_ms, f.codec, f.has_audio, pf.name, pf.spoiler";

// Reads kFileColumns.
File ReadFile(RowReader& row);

// SQL of a text column with @mentions masked, if the settings ask for it.
std::string VisibleText(const Settings& settings, std::string_view column);

// Columns of `posts p JOIN threads t` that ReadPosts takes.
std::string PostFields(const Settings& settings);

// Reads the posts and loads their files, links, reactions and polls.
std::vector<Post> ReadPosts(
    userver::storages::postgres::Cluster& cluster,
    const Settings& settings,
    const userver::storages::postgres::ResultSet& rows
);

}  // namespace pabochan
