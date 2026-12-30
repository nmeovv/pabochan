# pabochan: Go and C++ (userver) compared

Measured on 30 December 2026. Go is `rawizhere/pabochan` at `1b97d19`. Tools and data come from `bench/HANDOFF.md`.

## Result

Median requests per second of three runs, and the difference from Go.

| Page | Go | C++, gzip 3 | | C++, gzip 1 | |
|---|---|---|---|---|---|
| `/` | 52,091 | 72,572 | +39% | 84,611 | +62% |
| `/b/` | 10,802 | 10,287 | -5% | 16,772 | +55% |
| `/b/9500` | 36,732 | 58,189 | +58% | 69,196 | +88% |
| `/k/1300` | 11,264 | 8,712 | -23% | 12,659 | +12% |
| `/releases/` | 21,077 | 26,847 | +27% | 30,059 | +43% |
| `/b/?page=2` | 30,977 | 43,253 | +40% | 55,421 | +79% |
| `/static/app.css` | 18,152 | 20,766 | +14% | 34,356 | +89% |

Compressed page size in bytes:

| Page | Go | C++, gzip 3 | C++, gzip 1 |
|---|---|---|---|
| `/` | 2,630 | 2,692 | 2,699 |
| `/b/` | 16,825 | 17,513 | 19,130 |
| `/b/9500` | 3,975 | 3,966 | 4,027 |
| `/k/1300` | 10,149 | 10,005 | 11,091 |
| `/releases/` | 7,361 | 7,343 | 7,397 |
| `/b/?page=2` | 5,011 | 5,054 | 5,253 |
| `/static/app.css` | 14,563 | 14,447 | 15,944 |

## Whole-page cache, a separate result

`PAGE_CACHE=whole` keeps the finished HTML and fills in only the parts that belong to one visitor. Go does not work this way, so these numbers are not part of the comparison above. Requests per second, one quiet run each:

| Page | Go | gzip 3, parts | gzip 3, whole | gzip 1, parts | gzip 1, whole |
|---|---|---|---|---|---|
| `/` | 52,573 | 72,273 | 73,123 | 90,259 | 92,898 |
| `/b/` | 11,413 | 10,395 | 10,703 | 17,280 | 17,326 |
| `/b/9500` | 37,341 | 59,922 | 59,685 | 73,499 | 78,315 |
| `/k/1300` | 11,703 | 8,929 | 8,989 | 13,356 | 12,668 |
| `/releases/` | 22,725 | 27,291 | 48,019 | 31,111 | 61,989 |
| `/b/?page=2` | 33,184 | 43,343 | 43,654 | 60,905 | 61,248 |
| `/static/app.css` | 20,263 | 20,901 | 20,600 | 36,073 | 35,403 |

- Only `/releases/` gains much: 1.8 times at gzip 3 and 2.0 times at gzip 1. It has no form, so nothing in it belongs to one visitor. The other pages differ by 8% or less, which one run cannot tell from noise.
- Rounds 2 and 3 ran while other programs used up to 4.5 cores and came out mostly 5 to 20% lower. They show the same gain on `/releases/` and are kept in `bench/results/noisy/whole-page/`.
- 648 parallel answers with different cookies were all correct, and every captcha was unique. A data change clears the cache.
- Not checked: the change of the Korean date at midnight, which moves the calendar's status.

## Blood, from the handoff

`HANDOFF.md` has one run of a full rewrite in Blood 0.0.26, on a VM with 8 x86-64 cores. Its code has since been published on the `feat/blood` branch, but it was not measured again here. Requests per second from two machines cannot be compared directly, so each version is divided by Go on its own machine. The C++ setup is the one closest to Blood: gzip 1 and whole pages cached, one run.

| Page | C++ / Go | Blood / Go | Blood for any x86-64 / Go | Go there, req/s | Blood there, req/s | Go there, CPU us/req | Blood there, CPU us/req |
|---|---|---|---|---|---|---|---|
| `/` | 1.77× | 1.34× | 1.32× | 69,264 | 92,942 | 88 | 47 |
| `/b/` | 1.52× | 2.04× | 1.48× | 12,099 | 24,689 | 569 | 286 |
| `/b/9500` | 2.10× | 2.03× | not measured | 39,377 | 80,132 | 163 | 65 |
| `/k/1300` | 1.08× | 1.92× | 1.04× | 13,151 | 25,309 | 519 | 271 |
| `/releases/` | 2.73× | 3.00× | 2.96× | 25,197 | 75,519 | 239 | 70 |
| `/b/?page=2` | 1.85× | 2.12× | not measured | 33,846 | 71,878 | 193 | 77 |
| `/static/app.css` | 1.75× | 2.52× | not measured | 16,383 | 41,297 | 416 | 163 |

- The main Blood build uses AVX2 (x86-64-v3). The build for any x86-64 is about level with C++ on `/b/` and `/k/1300`.
- The processor, the core count and possibly the gzip library differ, so this does not show which language is faster.
- Memory at the start and after the load: Blood 20 and 182 MB, Go there 44 and 177 MB. Program size: Blood 7.0 MB, Go there 18.8 MB.
- The handoff does not say how many Blood requests failed.

## All runs

### go

| Page | req/s (all runs) | median req/s | p50 ms | p99 ms | CPU us/req | bad |
|---|---|---|---|---|---|---|
| `/` | 53870, 52091, 50386 | 52091 | 0.52 | 2.90 | 54 | 0 |
| `/b/` | 11343, 10802, 10160 | 10802 | 2.57 | 11.44 | 330 | 0 |
| `/b/9500` | 36732, 35880, 37278 | 36732 | 0.77 | 3.46 | 86 | 0 |
| `/k/1300` | 10053, 11264, 11656 | 11264 | 2.28 | 12.96 | 321 | 0 |
| `/releases/` | 21077, 20024, 21858 | 21077 | 1.40 | 3.29 | 118 | 0 |
| `/b/?page=2` | 30977, 30560, 31982 | 30977 | 0.91 | 4.23 | 104 | 0 |
| `/static/app.css` | 18068, 19942, 18152 | 18152 | 1.54 | 6.99 | 190 | 0 |

Memory idle VmRSS: 37 MB
Memory after VmRSS: 153 MB
Memory after VmHWM: 163 MB

### cpp3

| Page | req/s (all runs) | median req/s | p50 ms | p99 ms | CPU us/req | bad |
|---|---|---|---|---|---|---|
| `/` | 74367, 72572, 70884 | 72572 | 0.42 | 1.14 | 40 | 0 |
| `/b/` | 8900, 10287, 10398 | 10287 | 3.22 | 7.54 | 363 | 0 |
| `/b/9500` | 56810, 58189, 60002 | 58189 | 0.52 | 1.53 | 54 | 0 |
| `/k/1300` | 7788, 8860, 8712 | 8712 | 3.78 | 8.76 | 433 | 0 |
| `/releases/` | 26847, 26119, 27303 | 26847 | 0.97 | 5.10 | 95 | 0 |
| `/b/?page=2` | 43383, 43253, 42219 | 43253 | 0.72 | 1.81 | 78 | 0 |
| `/static/app.css` | 18732, 20766, 20867 | 20766 | 1.56 | 3.51 | 176 | 0 |

Memory idle VmRSS: 48 MB
Memory after VmRSS: 102 MB
Memory after VmHWM: 102 MB

### cpp1

| Page | req/s (all runs) | median req/s | p50 ms | p99 ms | CPU us/req | bad |
|---|---|---|---|---|---|---|
| `/` | 84611, 89311, 79947 | 84611 | 0.35 | 1.12 | 31 | 0 |
| `/b/` | 16772, 17245, 16261 | 16772 | 1.93 | 4.53 | 220 | 0 |
| `/b/9500` | 69196, 71781, 67239 | 69196 | 0.43 | 1.26 | 41 | 0 |
| `/k/1300` | 12679, 12659, 12217 | 12659 | 2.60 | 6.26 | 297 | 0 |
| `/releases/` | 28607, 31158, 30059 | 30059 | 0.85 | 4.75 | 75 | 0 |
| `/b/?page=2` | 58817, 53081, 55421 | 55421 | 0.54 | 1.62 | 54 | 0 |
| `/static/app.css` | 35286, 34356, 33808 | 34356 | 0.91 | 2.18 | 100 | 0 |

Memory idle VmRSS: 48 MB
Memory after VmRSS: 110 MB
Memory after VmHWM: 110 MB

## Setup

- Apple M3 Pro, Colima VM with 4 arm64 cores and 8 GB. The load generator, server and Postgres 18.7 share those cores.
- Every run started a fresh server, and only that server was running. The order rotated between rounds. Load: `load PORT 3 32`, the page order of the handoff.
- Other programs on the Mac used about 0.4 to 1.8 of its 12 cores during the runs, and 2.5 cores just before one of them (`cpp1`, round 1).
- Go 1.27.5, `make build`. Gzip by `klauspost/compress` 1.21.0, default level.
- C++20, GCC 13.3.0, `-O3 -DNDEBUG`, no LTO. userver 3.3, libpq, libdeflate 1.19.
- Program size after `strip`: C++ 6.0 MB plus 47 shared libraries of 29.7 MB in total; Go 17.4 MB, static.

## What is cached

In the comparison, both versions cache the shared part of a page per language (64 MB limit, cleared after a data change) and build the rest for every request. Neither keeps compressed copies. Go learns of changes from its own writes; C++ learns from `NOTIFY pabochan_changed`.

## Checks

- `compare.py` prints `same` for the 7 pages with 5 cookie sets, for all public threads, and for a set of page numbers, filters and errors.
- Markup: 388,110 inputs match Go. Templates: 9,824 fixtures match Go byte for byte.
- Hostile text in a subject, author, post body and board description comes out escaped and matches Go.
- Built with `-fsanitize=address,undefined`: no reports under load, reloads and clean stops.

## What the C++ version does not have

- `/all/`, `/rooms/`, catalogs, `?post=` links and release search answer 404.
- Captcha pictures and sound are not served, although captchas are issued and stored as in Go.
- Posting, uploads, Telegram, rooms, staff pages and all background jobs. Go runs its jobs during the measurements.
- Go hashes the visitor's address twice on every page for rate limits and bans; C++ does not.
- Responses carry `Content-Length`, `Connection: keep-alive` and an empty `Server` header; Go sends compressed pages in chunks.
