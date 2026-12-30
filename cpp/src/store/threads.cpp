#include "store/threads.hpp"

#include <algorithm>
#include <unordered_map>

#include <fmt/format.h>

#include <userver/storages/postgres/cluster.hpp>
#include <userver/storages/postgres/io/array_types.hpp>

#include "store/errors.hpp"
#include "store/posts.hpp"
#include "store/row_reader.hpp"

namespace pabochan {
namespace {

namespace pg = userver::storages::postgres;

constexpr auto kHost = pg::ClusterHostType::kMaster;

constexpr std::string_view kLiveThreads =
    " FROM threads t JOIN boards b ON b.slug = t.board "
    "WHERE t.archived_at IS NULL AND (t.board = $1 OR ($1 = 'all' AND NOT b.staff_only AND b.slug <> 'rooms'))";

constexpr std::string_view kThreadOrder =
    " ORDER BY ($1 <> 'all' AND t.sticky) DESC, t.bumped_at DESC, t.id DESC";

std::string ThreadFields(const Settings& settings) {
    return fmt::format(
        "t.id, t.board, {} AS subject, t.sticky, t.locked, t.archived_at, t.post_count, t.file_count, t.bumped_at, "
        "EXISTS (SELECT FROM telegram_bridges WHERE thread_id = t.id AND chat_id IS NOT NULL) AS chat, "
        "EXISTS(SELECT FROM telegram_topics x WHERE x.thread_id=t.id AND x.enabled AND NOT x.broken) AS topic, "
        "EXISTS(SELECT FROM telegram_bridges b WHERE b.chat_id IS NOT NULL AND b.thread_id IS DISTINCT FROM t.id "
        "AND ((b.board=t.board AND b.thread_topics) OR (t.board='rooms' AND b.room_topics))) AS can_topic",
        VisibleText(settings, "t.subject")
    );
}

// Reads ThreadFields.
Thread ReadThread(RowReader& row) {
    Thread thread;
    row >> thread.id >> thread.board >> thread.subject >> thread.sticky >> thread.locked >> thread.archived_at >>
        thread.post_count >> thread.file_count;
    row.Skip() >> thread.chat >> thread.topic;
    row.Skip();
    return thread;
}

// Selects the opening post of each listed thread and the replies that the clause picks.
std::string OpeningAnd(const Settings& settings, std::string_view clause) {
    return fmt::format(
        "SELECT {} FROM threads t CROSS JOIN LATERAL ("
        "(SELECT * FROM posts WHERE id = t.id) "
        "UNION ALL "
        "(SELECT * FROM posts WHERE thread_id = t.id AND id <> t.id {})"
        ") p WHERE t.id = ANY($1) ORDER BY p.id",
        PostFields(settings),
        clause
    );
}

// Loads the opening post and the last replies of each thread.
void FillThreads(pg::Cluster& cluster, const Settings& settings, std::vector<Thread>& threads, int replies) {
    if (threads.empty()) return;
    std::vector<std::int64_t> ids;
    ids.reserve(threads.size());
    std::unordered_map<std::int64_t, Thread*> index;
    for (auto& thread : threads) {
        ids.push_back(thread.id);
        index.emplace(thread.id, &thread);
    }
    const auto rows =
        cluster.Execute(kHost, OpeningAnd(settings, "ORDER BY id DESC LIMIT $2"), ids, std::int64_t{replies});
    for (auto& post : ReadPosts(cluster, settings, rows)) {
        auto& posts = index.at(post.thread_id)->posts;
        posts.push_back(std::move(post));
    }
}

}  // namespace

ThreadList LoadBoardPage(
    pg::Cluster& cluster,
    const Settings& settings,
    const std::string& slug,
    std::int64_t number
) {
    const auto count = cluster.Execute(kHost, fmt::format("SELECT count(*){}", kLiveThreads), slug)
                           .AsSingleRow<std::int64_t>();
    ThreadList page;
    page.total_pages = static_cast<int>(std::max<std::int64_t>(1, (count + kThreadsPerPage - 1) / kThreadsPerPage));
    if (number < 1 || number > page.total_pages) throw NotFoundError{};

    const auto rows = cluster.Execute(
        kHost,
        fmt::format("SELECT {}{}{} LIMIT $2 OFFSET $3", ThreadFields(settings), kLiveThreads, kThreadOrder),
        slug,
        std::int64_t{kThreadsPerPage},
        (number - 1) * kThreadsPerPage
    );
    page.threads.reserve(rows.Size());
    for (const auto& row : rows) {
        RowReader reader{row};
        page.threads.push_back(ReadThread(reader));
    }
    FillThreads(cluster, settings, page.threads, kPreviewReplies);
    return page;
}

std::vector<Card> LoadCatalog(pg::Cluster& cluster, const Settings& settings, const std::string& slug, int limit) {
    const auto rows = cluster.Execute(
        kHost,
        fmt::format(
            "WITH picked AS (SELECT t.*{0}{1} LIMIT $2) "
            "SELECT {2}, {3} AS body FROM picked t JOIN posts p ON p.id = t.id{1}",
            kLiveThreads,
            kThreadOrder,
            ThreadFields(settings),
            VisibleText(settings, "p.body")
        ),
        slug,
        std::int64_t{limit}
    );
    std::vector<Card> cards;
    cards.reserve(rows.Size());
    std::vector<std::int64_t> ids;
    std::unordered_map<std::int64_t, Card*> index;
    for (const auto& row : rows) {
        RowReader reader{row};
        auto& card = cards.emplace_back();
        card.thread = ReadThread(reader);
        reader >> card.body;
        ids.push_back(card.thread.id);
        index.emplace(card.thread.id, &card);
    }
    if (cards.empty()) return cards;

    const auto covers = cluster.Execute(
        kHost,
        fmt::format(
            "SELECT DISTINCT ON (pf.post_id) pf.post_id, {} FROM post_files pf JOIN files f ON f.id = pf.file_id "
            "WHERE pf.post_id = ANY($1) ORDER BY pf.post_id, pf.position",
            kFileColumns
        ),
        ids
    );
    for (const auto& row : covers) {
        std::int64_t post_id{};
        RowReader reader{row};
        reader >> post_id;
        index.at(post_id)->cover = ReadFile(reader);
    }
    return cards;
}

Thread LoadThreadPage(
    pg::Cluster& cluster,
    const Settings& settings,
    std::int64_t id,
    std::int64_t number,
    int size
) {
    const auto found =
        cluster.Execute(kHost, fmt::format("SELECT {} FROM threads t WHERE t.id = $1", ThreadFields(settings)), id);
    if (found.IsEmpty()) throw NotFoundError{};
    RowReader reader{found.Front()};
    std::vector<Thread> threads;
    threads.push_back(ReadThread(reader));
    auto& thread = threads.front();
    if (number < 0 || number > thread.Pages(size)) throw NotFoundError{};

    if (number == 0) {
        FillThreads(cluster, settings, threads, size);
    } else {
        const auto rows = cluster.Execute(
            kHost,
            OpeningAnd(settings, "ORDER BY id LIMIT $2 OFFSET $3"),
            std::vector{id},
            std::int64_t{size},
            (number - 1) * size
        );
        thread.posts = ReadPosts(cluster, settings, rows);
    }
    return std::move(thread);
}

}  // namespace pabochan
