#pragma once

#include <cstddef>
#include <string>

#include "view/format.hpp"
#include "view/view.hpp"

namespace pabochan::view {

// Interface texts that repeat in every post, translated and escaped once.
struct PostTexts;
const PostTexts& PostTextsFor(Lang lang);

// Appends the posts of one page.
class PostWriter {
public:
    explicit PostWriter(const Context& context);

    // `first` marks the post whose first picture loads with priority.
    void Append(std::string& out, const Post& post, bool first);

private:
    void AppendHeader(std::string& out, const Post& post);
    void AppendFile(std::string& out, const File& file, bool priority) const;
    void AppendPoll(std::string& out, const Post& post) const;
    void AppendReactions(std::string& out, const Post& post) const;

    Lang lang_;
    const PostTexts& texts_;
    Clock clock_;
    std::string search_prefix_;
};

void AppendThumb(std::string& out, Lang lang, const File& file, bool eager, bool priority);

// A generous guess of the HTML size, for reserve.
std::size_t EstimatePost(const Post& post);

}  // namespace pabochan::view
