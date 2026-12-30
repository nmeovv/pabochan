#include "store/posts.hpp"

#include <chrono>
#include <cstdint>
#include <unordered_map>

#include <fmt/format.h>

#include <userver/storages/postgres/cluster.hpp>
#include <userver/storages/postgres/io/array_types.hpp>
#include <userver/storages/postgres/options.hpp>

namespace pabochan {
namespace {

namespace pg = userver::storages::postgres;

using Ids = std::vector<std::int64_t>;
using PostIndex = std::unordered_map<std::int64_t, Post*>;

// As in Go, the plan of the links depends on the real numbers, so the statement is not prepared.
constexpr pg::CommandControl kUnprepared{
    std::chrono::seconds{10},
    std::chrono::seconds{10},
    pg::CommandControl::PreparedStatementsOptionOverride::kDisabled,
};

void FillReactions(pg::Cluster& cluster, const Ids& ids, const PostIndex& posts) {
    const auto rows = cluster.Execute(
        pg::ClusterHostType::kMaster,
        "SELECT post_id, emoji, "
        "sum(votes) AS total, coalesce(sum(votes) FILTER (WHERE message_id > 0), 0) AS telegram "
        "FROM post_reactions WHERE post_id = ANY($1) "
        "GROUP BY post_id, emoji ORDER BY post_id, total DESC, emoji",
        ids
    );
    for (const auto& [id, post] : posts) post->reactions_enabled = true;
    for (const auto& row : rows) {
        std::int64_t post_id{};
        Reaction reaction;
        RowReader{row} >> post_id >> reaction.emoji >> reaction.total >> reaction.telegram;
        posts.at(post_id)->reactions.push_back(std::move(reaction));
    }
}

void FillPolls(pg::Cluster& cluster, const Settings& settings, const Ids& ids, const PostIndex& posts) {
    const auto rows = cluster.Execute(
        pg::ClusterHostType::kMaster,
        fmt::format(
            "SELECT p.id AS poll_id, p.post_id, {} AS question, "
            "o.id, o.position, {} AS label, count(v.actor) AS votes "
            "FROM polls p JOIN poll_options o ON o.poll_id = p.id "
            "LEFT JOIN poll_votes v ON v.option_id = o.id "
            "WHERE p.post_id = ANY($1) "
            "GROUP BY p.id, o.id ORDER BY p.id, o.position",
            VisibleText(settings, "p.question"),
            VisibleText(settings, "o.label")
        ),
        ids
    );
    for (const auto& row : rows) {
        std::int64_t post_id{};
        std::string question;
        PollOption option;
        RowReader reader{row};
        reader.Skip() >> post_id >> question >> option.id;
        reader.Skip() >> option.label >> option.votes;

        auto& poll = posts.at(post_id)->poll;
        if (!poll) poll = Poll{.question = std::move(question), .total = 0, .options = {}};
        poll->total += option.votes;
        poll->options.push_back(std::move(option));
    }
}

void FillFiles(pg::Cluster& cluster, const Ids& ids, const PostIndex& posts) {
    const auto rows = cluster.Execute(
        pg::ClusterHostType::kMaster,
        fmt::format(
            "SELECT pf.post_id, {} FROM post_files pf JOIN files f ON f.id = pf.file_id "
            "WHERE pf.post_id = ANY($1) ORDER BY pf.post_id, pf.position",
            kFileColumns
        ),
        ids
    );
    for (const auto& row : rows) {
        std::int64_t post_id{};
        RowReader reader{row};
        reader >> post_id;
        posts.at(post_id)->files.push_back(ReadFile(reader));
    }
}

void FillLinks(pg::Cluster& cluster, const Ids& ids, const PostIndex& posts) {
    const auto rows = cluster.Execute(
        pg::ClusterHostType::kMaster,
        kUnprepared,
        "WITH links AS ("
        "SELECT source AS owner, target AS other, false AS reply FROM post_links WHERE source = ANY($1) "
        "UNION ALL "
        "SELECT target, source, true FROM post_links WHERE target = ANY($1)"
        ") "
        "SELECT l.owner, l.reply, p.id, p.thread_id, t.board, b.staff_only "
        "FROM links l JOIN posts p ON p.id = l.other "
        "JOIN threads t ON t.id = p.thread_id JOIN boards b ON b.slug = t.board "
        "ORDER BY p.id",
        ids
    );
    for (const auto& row : rows) {
        std::int64_t owner{};
        bool reply{};
        bool staff_only{};
        Link link;
        RowReader{row} >> owner >> reply >> link.post_id >> link.thread_id >> link.board >> staff_only;

        auto& post = *posts.at(owner);
        if (staff_only && post.board != link.board) continue;
        if (reply) {
            post.replies.push_back(std::move(link));
        } else {
            const auto id = link.post_id;
            post.links.insert_or_assign(id, std::move(link));
        }
    }
}

}  // namespace

File ReadFile(RowReader& row) {
    File file;
    row.Skip() >> file.sha256 >> file.kind >> file.ext >> file.size >> file.width >> file.height >> file.thumb_ext >>
        file.thumb_width >> file.thumb_height >> file.duration_ms >> file.codec >> file.has_audio >> file.name >>
        file.spoiler;
    return file;
}

std::string VisibleText(const Settings& settings, std::string_view column) {
    if (!settings.mask_mentions) return std::string{column};
    return fmt::format("CASE WHEN strpos({0}, '@') > 0 THEN mask_mentions({0}) ELSE {0} END", column);
}

std::string PostFields(const Settings& settings) {
    return fmt::format(
        "p.id, p.thread_id, t.board, {} AS body, p.rolls, p.sage, p.by_op, p.capcode, {} AS author, "
        "p.tripcode, p.icon, p.sticker_id, p.source, p.created_at",
        VisibleText(settings, "p.body"),
        VisibleText(settings, "p.author")
    );
}

std::vector<Post> ReadPosts(pg::Cluster& cluster, const Settings& settings, const pg::ResultSet& rows) {
    std::vector<Post> posts;
    posts.reserve(rows.Size());
    for (const auto& row : rows) {
        auto& post = posts.emplace_back();
        RowReader{row} >> post.id >> post.thread_id >> post.board >> post.body >> post.rolls >> post.sage >>
            post.by_op >> post.capcode >> post.author >> post.tripcode >> post.icon >> post.sticker_id >>
            post.source >> post.created_at;
    }
    if (posts.empty()) return posts;

    Ids ids;
    ids.reserve(posts.size());
    PostIndex index;
    index.reserve(posts.size());
    for (auto& post : posts) {
        ids.push_back(post.id);
        index.emplace(post.id, &post);
    }
    if (settings.reactions) FillReactions(cluster, ids, index);
    if (settings.polls) FillPolls(cluster, settings, ids, index);
    FillFiles(cluster, ids, index);
    FillLinks(cluster, ids, index);
    return posts;
}

}  // namespace pabochan
