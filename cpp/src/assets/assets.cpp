#include "assets/assets.hpp"

#include <algorithm>
#include <stdexcept>
#include <unordered_map>
#include <vector>

#include <userver/crypto/hash.hpp>

#include "assets/embedded_files.hpp"

namespace pabochan {
namespace {

using AssetMap = std::unordered_map<std::string, Asset>;

constexpr std::string_view kIconPrefix = "icons/";
constexpr std::size_t kVersionLength = 12;
constexpr std::size_t kETagLength = 32;

std::string ContentTypeOf(std::string_view name) {
    const auto extension = name.substr(std::min(name.rfind('.'), name.size()));
    if (extension == ".css") return "text/css; charset=utf-8";
    if (extension == ".js") return "text/javascript; charset=utf-8";
    if (extension == ".txt") return "text/plain; charset=utf-8";
    if (extension == ".svg") return "image/svg+xml";
    if (extension == ".png") return "image/png";
    if (extension == ".woff2") return "font/woff2";
    throw std::runtime_error("no content type for static file " + std::string{name});
}

std::string HashPrefix(std::string_view data, std::size_t length) {
    return userver::crypto::hash::Sha256(data).substr(0, length);
}

struct Assets {
    AssetMap files;
    AssetMap icons;
};

Assets LoadAssets() {
    Assets assets;
    for (const auto& file : EmbeddedFiles()) {
        Asset asset{std::make_shared<const std::string>(file.data), ContentTypeOf(file.name), {}};
        if (file.name.starts_with(kIconPrefix)) {
            asset.etag = '"' + HashPrefix(file.data, kETagLength) + '"';
            assets.icons.emplace(file.name.substr(kIconPrefix.size()), std::move(asset));
        } else {
            assets.files.emplace(file.name, std::move(asset));
        }
    }
    return assets;
}

const Assets& GetAssets() {
    static const Assets assets = LoadAssets();
    return assets;
}

const Asset* Find(const AssetMap& map, const std::string& name) {
    const auto it = map.find(name);
    return it == map.end() ? nullptr : &it->second;
}

}  // namespace

const Asset* FindStaticFile(const std::string& name) { return Find(GetAssets().files, name); }

const Asset* FindIcon(const std::string& name) { return Find(GetAssets().icons, name); }

std::string AssetUrl(std::string_view name) {
    const std::string key{name};
    const auto* asset = FindStaticFile(key);
    if (!asset) throw std::runtime_error("no static file " + key);
    return "/static/" + key + "?v=" + HashPrefix(*asset->body, kVersionLength);
}

std::string ScriptUrl() {
    std::vector<EmbeddedFile> scripts;
    for (const auto& file : EmbeddedFiles()) {
        if (file.name.ends_with(".js")) scripts.push_back(file);
    }
    std::ranges::sort(scripts, {}, &EmbeddedFile::name);

    std::string hashed;
    for (const auto& script : scripts) {
        hashed += "static/";
        hashed += script.name;
        hashed += script.data;
    }
    return "/static/js/" + HashPrefix(hashed, kVersionLength) + "/app.js";
}

}  // namespace pabochan
