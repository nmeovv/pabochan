# pabochan in C++

A C++20 port of the read-only pages, built on userver, to compare its speed and memory with the Go version. It is an experiment, not a replacement: there is no posting, uploads, Telegram, staff panel or rooms.

## Where to look

Start with `src/main.cpp`, which lists every component, then follow one page: `src/handlers/boards.cpp`, `src/web/page_handler.cpp`, `src/store/threads.cpp`, `src/view/board.cpp`.

| C++ | Go | What it does |
|---|---|---|
| `src/handlers/` | `internal/web` | one file per page |
| `src/web/` | `internal/web` (`cache.go` and others) | page cache, gzip, headers, cookies |
| `src/view/` | `internal/web/view` | HTML, byte for byte the same as the templ output |
| `src/markup/`, `src/i18n/` | `internal/web/view` | post markup and Russian text |
| `src/store/`, `src/model/` | `internal/store`, `internal/board` | SQL reads and types |
| `src/forms/` | `internal/web` | form stamps and captchas |

- `docker/`: the build image and the userver build.
- `configs/static_config.yaml`: the userver settings.
- `bench/`: load tests, comparisons with Go and saved results. `bench/HANDOFF.md` is the original task.
- `results.html`, `results.png`: Go, C++ and Blood in one chart, made by `bench/make-results.py`.
- `REPORT.md`: all numbers, checks and what is missing.

`go.mod` only keeps the Go files in `bench/` out of the main module.
