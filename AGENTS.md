# pabochan

A server-rendered imageboard. Blood 0.0.26 with its `http`, `sql.pg`, `html` and `image` packages, plain CSS and native JavaScript modules.

## Commands

- `make build` writes the program to `./chan`. Start it from the root of the repository.
- `make test` needs ffmpeg and no database.
- `make lint` before every commit.
- `blood guide list` and `blood show --docs NAME` explain the language and its library.

## Layout

Each folder in `src` is one namespace.

- `chan`: `main`, the layers, the commands and the background jobs.
- `board`: failures, limits, roles and settings rules. No I/O.
- `posts`, `markup`: rules and texts of a post, its marks and their HTML. No I/O.
- `store`: all SQL. Rules that need consistent data run in its transactions.
- `posting`: the one path that creates posts, for the site and for Telegram.
- `media`: file checks, metadata removal, thumbnails, compression, file bans.
- `telegram`: the bot. Reads `telegram_inbox`, writes from `telegram_outbox`.
- `rooms`: the clock and commands of the video rooms, and the YouTube Data API.
- `releases`: copies the K-pop release calendar from its source on a schedule.
- `live`: server-sent events.
- `web`: routes, handlers, the visitor, limits and caches. `pages`: the HTML and the Russian text.
- `assets`: static files, uploads and stickers. `captcha`, `config`, `db` (migrations) and `staff` (account commands).
- `identity` and `curl`: C bindings to libcrypto, libargon2 and libcurl, and the start of other programs.
- `migrations`: the SQL files, named and versioned as goose does.
- `static/*.js`: `app.js` (posts, forms, menus), `navigation.js` (page changes while a room stays open), `live.js` (live updates), `previews.js` (post previews), `viewer.js` (file viewer), `lens.js` (picture upload to Google Lens), `ui.js` (i18n, storage, dialog and server HTML helpers), `players.js` (embeds), `pickers.js` (icons/stickers/uploads), `reactions.js` (reaction buttons), `rooms.js` (room panel and queue), `roomplayer.js` (the YouTube frame of a room), `roomwindow.js` (a room over the page), `composer.js` (reply window and phone bar), `captcha.js` (the captcha box: show, hide, renew, sound), `menu.js` (popover menus), `movable.js` (dragging a dialog).

## Rules

- Writes that change what a page shows must raise `store.Changes`. The page cache in `src/web/cache.blood` depends on it.
- Rules about a new post go into `posting.check`, so the site and Telegram share them. Writes to an open room go through the commands of `rooms.Service`, which update every viewer.
- The app runs as one instance: the page cache, live updates, captchas and rate limiters are in memory.
- A trap (an index out of range, a slice inside a character, an overflow) ends the process. Check visitor input before you index it.
- Handlers run on worker threads. `web.Server` runs on the reactor thread and must not block.
- Never edit a migration that has been deployed. Add a new one.
- Every new feature that an admin may want to turn off gets a field in `store.Settings` or `store.BridgeOptions`, with a safe default. A `store.Settings` field needs an input named like its JSON key, and a number needs a line in `board.setting_ranges`.
- Pages must work without JavaScript. The CSP forbids inline scripts and styles.
- Never log or store a raw visitor address, and never put the bot token into an error.
- Fail with `board.Failure.Invalid` for mistakes the visitor can fix. Its text is shown as is, or in Russian from `src/pages/i18n.blood`.
- The project is in English: code, comments, docs and new interface text, in Telegram too. Russian is an optional translation of the pages visitors see: wrap their text in `pages.tr` or `pages.translate` and add the Russian to `pages.tr`. The staff panel and Telegram are only in English.
- Labels use plain text or `[brackets]`, not emoji.
- Comments take one line and explain why.
