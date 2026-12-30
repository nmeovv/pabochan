# pabochan in C++

A C++20 port of the read-only pages, built on userver, to compare its speed and memory with the Go version. It is an experiment, not a replacement: there is no posting, uploads, Telegram, staff panel or rooms.

## Run

Needs Docker on Linux and the test database from `bench/HANDOFF.md` on port 5441. From the root of the repository:

```sh
docker build -t pabochan-build - < cpp/docker/Dockerfile.build

# The first build also compiles userver.
docker run --rm -v "$PWD":/src:ro -v "$PWD/cpp":/project:ro -v pabochan-build:/build pabochan-build \
  sh -c 'cmake -S /project -B /build/release -GNinja -DCMAKE_BUILD_TYPE=Release && ninja -C /build/release -j4 pabochan'

docker run --rm --init --name pabochan-cpp --network host -v "$PWD/cpp":/project:ro -v pabochan-build:/build \
  -e DATABASE_URL='postgres://postgres:bench@127.0.0.1:5441/postgres?sslmode=disable' \
  pabochan-build sh /project/bench/start-cpp.sh release 1 whole
```

The server listens on 127.0.0.1:18932, so `load.go` and `compare.py` work with it as the handoff describes. The last two arguments are the gzip level and the page cache. `1 whole` is closest to Blood, and `3 parts` is closest to Go.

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
