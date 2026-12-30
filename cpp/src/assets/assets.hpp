#pragma once

#include <memory>
#include <string>
#include <string_view>

namespace pabochan {

struct Asset {
    std::shared_ptr<const std::string> body;
    std::string content_type;
    std::string etag;  // only icons have one, because their URLs carry no version
};

// Both return nullptr when there is no such file.
const Asset* FindStaticFile(const std::string& name);
const Asset* FindIcon(const std::string& name);

// "/static/app.css?v=<hash of the file>"
std::string AssetUrl(std::string_view name);

// "/static/js/<hash of all scripts>/app.js"
std::string ScriptUrl();

}  // namespace pabochan
