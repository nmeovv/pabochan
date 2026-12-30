// One blocking HTTP request over libcurl.so.4, and the start of the media tools. The library is loaded at run time because the build host has no curl headers.
#define _GNU_SOURCE
#include <arpa/inet.h>
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <netinet/in.h>
#include <poll.h>
#include <pthread.h>
#include <signal.h>
#include <spawn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

enum {
    CURLE_OK = 0,
    CURL_GLOBAL_DEFAULT = 3,
    CURL_SOCKET_BAD = -1,
    CURLPROTO_HTTP_HTTPS = 3,
    CURLOPT_NOPROGRESS = 43,
    CURLOPT_NOBODY = 44,
    CURLOPT_POST = 47,
    CURLOPT_SSL_VERIFYPEER = 64,
    CURLOPT_SSL_VERIFYHOST = 81,
    CURLOPT_NOSIGNAL = 99,
    CURLOPT_TIMEOUT_MS = 155,
    CURLOPT_CONNECTTIMEOUT_MS = 156,
    CURLOPT_PROTOCOLS = 181,
    CURLOPT_WRITEDATA = 10001,
    CURLOPT_URL = 10002,
    CURLOPT_PROXY = 10004,
    CURLOPT_READDATA = 10009,
    CURLOPT_POSTFIELDS = 10015,
    CURLOPT_HTTPHEADER = 10023,
    CURLOPT_HEADERDATA = 10029,
    CURLOPT_CUSTOMREQUEST = 10036,
    CURLOPT_XFERINFODATA = 10057,
    CURLOPT_OPENSOCKETDATA = 10164,
    CURLOPT_PROTOCOLS_STR = 10318,
    CURLOPT_WRITEFUNCTION = 20011,
    CURLOPT_READFUNCTION = 20012,
    CURLOPT_HEADERFUNCTION = 20079,
    CURLOPT_OPENSOCKETFUNCTION = 20163,
    CURLOPT_XFERINFOFUNCTION = 20219,
    CURLOPT_POSTFIELDSIZE_LARGE = 30120,
    CURLINFO_RESPONSE_CODE = 0x200002,
    CURL_READFUNC_ABORT = 0x10000000,
};

// Results below zero are ours; the ones above are codes of libcurl.
enum { NO_LIBCURL = -1, NOT_SENT = -2, BLOCKED = -3, TOO_LARGE = -4, HEADERS_LATE = -5, IDLE = -6, BAD_FILE = -7 };

enum { MAX_HEADERS = 128 * 1024, MAX_FILES = 32 };

struct curl_slist;
struct curl_sockaddr {
    int family;
    int socktype;
    int protocol;
    unsigned int addrlen;
    struct sockaddr addr;
};

static struct {
    int (*global_init)(long);
    void *(*init)(void);
    void (*cleanup)(void *);
    int (*setopt)(void *, int, ...);
    int (*perform)(void *);
    int (*getinfo)(void *, int, ...);
    struct curl_slist *(*append)(struct curl_slist *, const char *);
    void (*free_all)(struct curl_slist *);
    int ready;
} lib;

static void load_library(void) {
    void *so = dlopen("libcurl.so.4", RTLD_NOW | RTLD_LOCAL);
    if (!so) return;
    *(void **)&lib.global_init = dlsym(so, "curl_global_init");
    *(void **)&lib.init = dlsym(so, "curl_easy_init");
    *(void **)&lib.cleanup = dlsym(so, "curl_easy_cleanup");
    *(void **)&lib.setopt = dlsym(so, "curl_easy_setopt");
    *(void **)&lib.perform = dlsym(so, "curl_easy_perform");
    *(void **)&lib.getinfo = dlsym(so, "curl_easy_getinfo");
    *(void **)&lib.append = dlsym(so, "curl_slist_append");
    *(void **)&lib.free_all = dlsym(so, "curl_slist_free_all");
    lib.ready = lib.global_init && lib.init && lib.cleanup && lib.setopt && lib.perform && lib.getinfo
        && lib.append && lib.free_all && lib.global_init(CURL_GLOBAL_DEFAULT) == CURLE_OK;
}

struct prefix {
    uint8_t bytes[4];
    int bits;
};

static int in_prefix(const uint8_t *ip, const struct prefix *p) {
    for (int i = 0; i < p->bits; i++) {
        if ((ip[i / 8] ^ p->bytes[i / 8]) & (0x80 >> (i % 8))) return 0;
    }
    return 1;
}

static int is_public_v4(const uint8_t *ip) {
    static const struct prefix special[] = {
        {{0}, 8}, {{10}, 8}, {{100, 64}, 10}, {{127}, 8}, {{169, 254}, 16}, {{172, 16}, 12},
        {{192, 0, 0}, 24}, {{192, 0, 2}, 24}, {{192, 88, 99}, 24}, {{192, 168}, 16},
        {{198, 18}, 15}, {{198, 51, 100}, 24}, {{203, 0, 113}, 24}, {{224}, 3},
    };
    for (size_t i = 0; i < sizeof special / sizeof *special; i++) {
        if (in_prefix(ip, &special[i])) return 0;
    }
    return 1;
}

static int is_public_v6(const uint8_t *ip) {
    static const uint8_t mapped[12] = {0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff};
    // Teredo and 6to4 carry an IPv4 address, so a tunnel could lead back into the private network.
    static const struct prefix special[] = {
        {{0x20, 0x01, 0x00}, 23}, {{0x20, 0x01, 0x0d, 0xb8}, 32}, {{0x20, 0x02}, 16}, {{0x3f, 0xff, 0x00}, 20},
    };
    if (memcmp(ip, mapped, sizeof mapped) == 0) return is_public_v4(ip + 12);
    if ((ip[0] & 0xe0) != 0x20) return 0;
    for (size_t i = 0; i < sizeof special / sizeof *special; i++) {
        if (in_prefix(ip, &special[i])) return 0;
    }
    return 1;
}

int32_t pabochan_curl_is_public_ip(const uint8_t *text, size_t len) {
    char buf[INET6_ADDRSTRLEN];
    uint8_t ip[16];
    if (len == 0 || len >= sizeof buf) return 0;
    memcpy(buf, text, len);
    buf[len] = '\0';
    if (inet_pton(AF_INET, buf, ip) == 1) return is_public_v4(ip);
    if (inet_pton(AF_INET6, buf, ip) == 1) return is_public_v6(ip);
    return 0;
}

struct sink {
    uint8_t *data;
    size_t len, cap, max;
    int full;
};

struct reply {
    struct sink headers, body;
};

// A file that goes into the request body in front of the byte `at` of the text.
struct part {
    int fd;
    uint64_t at, left;
};

struct upload {
    const uint8_t *text;
    size_t text_len, sent;
    struct part parts[MAX_FILES];
    int count, next;
};

struct transfer {
    struct reply *reply;
    struct upload up;
    int public_only, blocked, late, save_fd, save_failed;
    uint64_t headers_ms, idle_ms, moved_at;
    int64_t moved;
};

static uint64_t now_ms(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return (uint64_t)t.tv_sec * 1000 + (uint64_t)t.tv_nsec / 1000000;
}

static size_t append(struct sink *s, const void *data, size_t n) {
    if (n > s->max - s->len) {
        s->full = 1;
        return 0;
    }
    if (n > s->cap - s->len) {
        size_t cap = s->cap * 2 > s->len + n ? s->cap * 2 : s->len + n;
        if (cap > s->max) cap = s->max;
        uint8_t *grown = realloc(s->data, cap);
        if (!grown) return 0;
        s->data = grown;
        s->cap = cap;
    }
    memcpy(s->data + s->len, data, n);
    s->len += n;
    return n;
}

static size_t on_body(char *data, size_t size, size_t n, void *arg) {
    struct transfer *t = arg;
    struct sink *body = &t->reply->body;
    n *= size;
    if (t->save_fd < 0) return append(body, data, n);
    if (n > body->max - body->len) {
        body->full = 1;
        return 0;
    }
    for (size_t done = 0; done < n;) {
        ssize_t w = write(t->save_fd, data + done, n - done);
        if (w < 0 && errno == EINTR) continue;
        if (w <= 0) {
            t->save_failed = 1;
            return 0;
        }
        done += (size_t)w;
    }
    body->len += n;
    return n;
}

static size_t on_read(char *out, size_t size, size_t n, void *arg) {
    struct upload *up = &((struct transfer *)arg)->up;
    n *= size;
    while (up->next < up->count && up->parts[up->next].at == up->sent) {
        struct part *p = &up->parts[up->next];
        if (p->left == 0) {
            up->next++;
            continue;
        }
        ssize_t r = read(p->fd, out, n < p->left ? n : p->left);
        if (r < 0 && errno == EINTR) continue;
        // The length was already sent, so a file that became shorter ends the request.
        if (r <= 0) return CURL_READFUNC_ABORT;
        p->left -= (uint64_t)r;
        return (size_t)r;
    }
    size_t end = up->next < up->count ? up->parts[up->next].at : up->text_len;
    if (n > end - up->sent) n = end - up->sent;
    memcpy(out, up->text + up->sent, n);
    up->sent += n;
    return n;
}

// `files` holds "OFFSET PATH" entries in the order of their offsets, each ended by a NUL. Adds the sizes to `total`.
static int open_parts(struct upload *up, const uint8_t *files, size_t len, uint64_t *total) {
    if (len > 0 && files[len - 1] != 0) return 0;
    for (size_t i = 0; i < len; i += strlen((const char *)files + i) + 1) {
        char *path;
        uint64_t at = strtoull((const char *)files + i, &path, 10);
        if (up->count == MAX_FILES || *path != ' ' || at > up->text_len || (up->count && at < up->parts[up->count - 1].at)) return 0;
        int fd = open(path + 1, O_RDONLY | O_CLOEXEC | O_NONBLOCK);
        if (fd < 0) return 0;
        struct stat info;
        up->parts[up->count++] = (struct part){.fd = fd, .at = at};
        if (fstat(fd, &info) != 0 || !S_ISREG(info.st_mode)) return 0;
        up->parts[up->count - 1].left = (uint64_t)info.st_size;
        *total += (uint64_t)info.st_size;
    }
    return 1;
}

static size_t on_header(char *data, size_t size, size_t n, void *arg) {
    struct sink *headers = &((struct transfer *)arg)->reply->headers;
    // An interim answer such as "100 Continue" comes before the real one.
    if (size * n >= 5 && memcmp(data, "HTTP/", 5) == 0) headers->len = 0;
    return append(headers, data, size * n);
}

// Checks the address that is dialled, so a DNS answer cannot change after the check.
static int on_socket(void *arg, int purpose, struct curl_sockaddr *a) {
    struct transfer *t = arg;
    (void)purpose;
    int is_public = 0;
    if (a->family == AF_INET) {
        is_public = is_public_v4((const uint8_t *)&((const struct sockaddr_in *)&a->addr)->sin_addr);
    } else if (a->family == AF_INET6) {
        is_public = is_public_v6((const uint8_t *)&((const struct sockaddr_in6 *)&a->addr)->sin6_addr);
    }
    if (t->public_only && !is_public) {
        t->blocked = 1;
        return CURL_SOCKET_BAD;
    }
    return socket(a->family, a->socktype | SOCK_CLOEXEC, a->protocol);
}

// curl's own low speed limit would end a long poll, which is silent until its headers.
static int on_progress(void *arg, int64_t dl_total, int64_t dl, int64_t ul_total, int64_t ul) {
    struct transfer *t = arg;
    (void)dl_total;
    (void)ul_total;
    uint64_t now = now_ms();
    if (dl + ul != t->moved) {
        t->moved = dl + ul;
        t->moved_at = now;
    }
    int waiting = t->reply->headers.len == 0;
    uint64_t limit = waiting ? t->headers_ms : t->idle_ms;
    if (limit > 0 && now - t->moved_at > limit) t->late = waiting ? HEADERS_LATE : IDLE;
    return t->late;
}

static char *c_string(const uint8_t *data, size_t len) {
    if (len == 0 || memchr(data, '\0', len)) return NULL;
    return strndup((const char *)data, len);
}

static int add_headers(struct curl_slist **list, const uint8_t *data, size_t len) {
    // Without this curl waits a second for "100 Continue" before it sends a larger body.
    if (!(*list = lib.append(NULL, "Expect:"))) return 0;
    for (size_t at = 0; at < len;) {
        const uint8_t *end = memchr(data + at, '\n', len - at);
        size_t line_len = (end ? (size_t)(end - data) : len) - at;
        char *line = c_string(data + at, line_len);
        struct curl_slist *next = line ? lib.append(*list, line) : NULL;
        free(line);
        if (!next) return 0;
        *list = next;
        at += line_len + 1;
    }
    return 1;
}

static void free_reply(struct reply *r) {
    if (!r) return;
    free(r->headers.data);
    free(r->body.data);
    free(r);
}

// Copies a reply into buffers of the reported sizes and frees it. The buffers may be empty.
void pabochan_curl_take(uint64_t handle, uint8_t *headers, size_t headers_len, uint8_t *body, size_t body_len) {
    struct reply *r = (struct reply *)(uintptr_t)handle;
    if (!r) return;
    if (headers_len > 0 && headers_len <= r->headers.len) memcpy(headers, r->headers.data, headers_len);
    if (body_len > 0 && body_len <= r->body.len) memcpy(body, r->body.data, body_len);
    free_reply(r);
}

// On 0 the caller must pass `out_reply` to pabochan_curl_take once. With `save_to` the reply body goes to that new file.
int32_t pabochan_curl_request(
    const uint8_t *method, size_t method_len, const uint8_t *url, size_t url_len,
    const uint8_t *headers, size_t headers_len, const uint8_t *body, size_t body_len,
    const uint8_t *files, size_t files_len, const uint8_t *save_to, size_t save_to_len,
    uint64_t connect_ms, uint64_t headers_ms, uint64_t idle_ms, uint64_t total_ms,
    uint64_t max_body, int32_t public_only,
    int32_t *out_status, uint64_t *out_reply, uint64_t *out_headers_len, uint64_t *out_body_len) {
    static pthread_once_t once = PTHREAD_ONCE_INIT;
    pthread_once(&once, load_library);
    if (!lib.ready) return NO_LIBCURL;

    int32_t rc = NOT_SENT;
    struct curl_slist *list = NULL;
    char *c_method = c_string(method, method_len);
    char *c_url = c_string(url, url_len);
    char *c_save = c_string(save_to, save_to_len);
    struct reply *reply = calloc(1, sizeof *reply);
    void *curl = lib.init();
    uint64_t send_len = body_len;
    struct transfer t = {
        .reply = reply, .up = {.text = body, .text_len = body_len}, .public_only = public_only, .save_fd = -1,
        .headers_ms = headers_ms, .idle_ms = idle_ms, .moved_at = now_ms(),
    };
    if (!c_method || !c_url || !reply || !curl || !add_headers(&list, headers, headers_len)) goto done;

    reply->headers.max = MAX_HEADERS;
    reply->body.max = max_body;
    if (!open_parts(&t.up, files, files_len, &send_len)
        || (save_to_len > 0 && (!c_save || (t.save_fd = open(c_save, O_WRONLY | O_CREAT | O_EXCL | O_CLOEXEC, 0600)) < 0))) {
        rc = BAD_FILE;
        goto done;
    }
    int bad = lib.setopt(curl, CURLOPT_URL, c_url);
    bad |= lib.setopt(curl, CURLOPT_SSL_VERIFYPEER, 1L);
    bad |= lib.setopt(curl, CURLOPT_SSL_VERIFYHOST, 2L);
    // Older versions than 7.85 know only the number.
    bad |= lib.setopt(curl, CURLOPT_PROTOCOLS_STR, "http,https") && lib.setopt(curl, CURLOPT_PROTOCOLS, (long)CURLPROTO_HTTP_HTTPS);
    bad |= lib.setopt(curl, CURLOPT_OPENSOCKETFUNCTION, on_socket);
    bad |= lib.setopt(curl, CURLOPT_OPENSOCKETDATA, &t);
    // Behind a proxy from the environment the address check would see the proxy, not the target.
    if (public_only) bad |= lib.setopt(curl, CURLOPT_PROXY, "");
    bad |= lib.setopt(curl, CURLOPT_NOSIGNAL, 1L);
    bad |= lib.setopt(curl, CURLOPT_CONNECTTIMEOUT_MS, (long)connect_ms);
    bad |= lib.setopt(curl, CURLOPT_TIMEOUT_MS, (long)total_ms);
    bad |= lib.setopt(curl, CURLOPT_NOPROGRESS, 0L);
    bad |= lib.setopt(curl, CURLOPT_XFERINFOFUNCTION, on_progress);
    bad |= lib.setopt(curl, CURLOPT_XFERINFODATA, &t);
    bad |= lib.setopt(curl, CURLOPT_WRITEFUNCTION, on_body);
    bad |= lib.setopt(curl, CURLOPT_WRITEDATA, &t);
    bad |= lib.setopt(curl, CURLOPT_HEADERFUNCTION, on_header);
    bad |= lib.setopt(curl, CURLOPT_HEADERDATA, &t);
    bad |= lib.setopt(curl, CURLOPT_HTTPHEADER, list);
    if (strcmp(c_method, "HEAD") == 0) {
        bad |= lib.setopt(curl, CURLOPT_NOBODY, 1L);
    } else if (strcmp(c_method, "GET") != 0 || send_len > 0) {
        bad |= lib.setopt(curl, CURLOPT_POST, 1L);
        bad |= lib.setopt(curl, CURLOPT_POSTFIELDSIZE_LARGE, (int64_t)send_len);
        if (t.up.count > 0) {
            bad |= lib.setopt(curl, CURLOPT_READFUNCTION, on_read);
            bad |= lib.setopt(curl, CURLOPT_READDATA, &t);
        } else {
            bad |= lib.setopt(curl, CURLOPT_POSTFIELDS, body_len > 0 ? (const char *)body : "");
        }
        bad |= lib.setopt(curl, CURLOPT_CUSTOMREQUEST, c_method);
    }
    if (bad) goto done;

    rc = lib.perform(curl);
    if (rc != CURLE_OK) {
        if (t.blocked) rc = BLOCKED;
        else if (reply->body.full) rc = TOO_LARGE;
        else if (t.save_failed) rc = BAD_FILE;
        else if (t.late) rc = t.late;
        goto done;
    }
    if (t.save_fd >= 0) {
        // A full disk may show only here.
        rc = close(t.save_fd) == 0 ? CURLE_OK : BAD_FILE;
        t.save_fd = -1;
        reply->body.len = 0;
        if (rc != CURLE_OK) {
            unlink(c_save);
            goto done;
        }
    }
    long status = 0;
    lib.getinfo(curl, CURLINFO_RESPONSE_CODE, &status);
    *out_status = (int32_t)status;
    *out_headers_len = reply->headers.len;
    *out_body_len = reply->body.len;
    *out_reply = (uint64_t)(uintptr_t)reply;
    reply = NULL;

done:
    if (list) lib.free_all(list);
    if (curl) lib.cleanup(curl);
    for (int i = 0; i < t.up.count; i++) close(t.up.parts[i].fd);
    if (t.save_fd >= 0) {
        close(t.save_fd);
        unlink(c_save);
    }
    free_reply(reply);
    free(c_save);
    free(c_url);
    free(c_method);
    return rc;
}

// The tools are run here and not with std.sys.run_bytes until serve in main.blood holds std.sys.Process.
enum { TOOL_FAULT = -1, TOOL_MISSING = -2, TOOL_TIMEOUT = -3, TOOL_TOO_LONG = -4, TOOL_MAX_ARGS = 96 };

static int split_nul(char *text, size_t len, char **out, int max) {
    int n = 0;
    for (size_t i = 0; i < len; i += strlen(text + i) + 1) {
        if (n == max) return -1;
        out[n++] = text + i;
    }
    out[n] = NULL;
    return n;
}

// Reads what is there. Returns 1 when the output does not fit; `keep` drops the excess instead.
static int read_tool(int *fd, uint8_t *buf, size_t cap, uint64_t *len, int keep) {
    uint8_t part[4096];
    // The rounds have a limit, so a tool that never stops writing cannot hold off the time limit.
    for (int round = 0; *fd >= 0 && round < 64; round++) {
        ssize_t n = read(*fd, part, sizeof part);
        if (n < 0 && errno == EINTR) continue;
        if (n < 0 && errno == EAGAIN) return 0;
        if (n <= 0) {
            close(*fd);
            *fd = -1;
            return 0;
        }
        size_t room = cap - *len, take = (size_t)n < room ? (size_t)n : room;
        memcpy(buf + *len, part, take);
        *len += take;
        if (take < (size_t)n && !keep) return 1;
    }
    return 0;
}

static int spawn_tool(pid_t *pid, char **argv, char **env, const char *cwd, int out, int err) {
    posix_spawn_file_actions_t files;
    posix_spawnattr_t attr;
    if (posix_spawn_file_actions_init(&files) != 0) return ENOMEM;
    if (posix_spawnattr_init(&attr) != 0) {
        posix_spawn_file_actions_destroy(&files);
        return ENOMEM;
    }
    sigset_t none, usual;
    sigemptyset(&none);
    sigemptyset(&usual);
    sigaddset(&usual, SIGPIPE);
    sigaddset(&usual, SIGINT);
    sigaddset(&usual, SIGTERM);
    int rc = posix_spawn_file_actions_addopen(&files, 0, "/dev/null", O_RDONLY, 0);
    if (!rc) rc = posix_spawn_file_actions_adddup2(&files, out, 1);
    if (!rc) rc = posix_spawn_file_actions_adddup2(&files, err, 2);
    // Other threads may hold sockets that are not marked close-on-exec.
    if (!rc) rc = posix_spawn_file_actions_addclosefrom_np(&files, 3);
    if (!rc && *cwd) rc = posix_spawn_file_actions_addchdir_np(&files, cwd);
    if (!rc) rc = posix_spawnattr_setsigmask(&attr, &none);
    if (!rc) rc = posix_spawnattr_setsigdefault(&attr, &usual);
    if (!rc) rc = posix_spawnattr_setpgroup(&attr, 0);
    if (!rc) rc = posix_spawnattr_setflags(&attr, POSIX_SPAWN_SETPGROUP | POSIX_SPAWN_SETSIGMASK | POSIX_SPAWN_SETSIGDEF);
    if (!rc) rc = posix_spawnp(pid, argv[0], &files, &attr, argv, env);
    posix_spawnattr_destroy(&attr);
    posix_spawn_file_actions_destroy(&files);
    return rc;
}

// `args` holds the program and its arguments, each ended by a NUL. Returns the exit code, 128 + signal, or TOOL_*.
int32_t pabochan_run_tool(const uint8_t *args, size_t args_len, const uint8_t *cwd, size_t cwd_len, uint64_t timeout_ms,
                          uint8_t *out, size_t out_cap, uint64_t *out_len, uint8_t *err, size_t err_cap, uint64_t *err_len) {
    *out_len = *err_len = 0;
    char *argv[TOOL_MAX_ARGS + 1], path[4096], home[4096], tmp[4096], dir[4000];
    if (args_len == 0 || args[args_len - 1] != 0 || cwd_len >= sizeof dir) return TOOL_FAULT;
    memcpy(dir, cwd, cwd_len);
    dir[cwd_len] = 0;
    // The tools read files of strangers, so they do not get the secrets in our environment.
    const char *search = getenv("PATH"), *own = cwd_len ? dir : "/tmp";
    if (snprintf(path, sizeof path, "PATH=%s", search ? search : "/usr/local/bin:/usr/bin:/bin") >= (int)sizeof path) return TOOL_FAULT;
    snprintf(home, sizeof home, "HOME=%s", own);
    snprintf(tmp, sizeof tmp, "TMPDIR=%s", own);
    char *env[] = {path, home, tmp, NULL};

    char *copy = malloc(args_len);
    if (!copy) return TOOL_FAULT;
    memcpy(copy, args, args_len);
    int o[2] = {-1, -1}, e[2] = {-1, -1}, rc = EMFILE;
    pid_t pid = 0;
    if (split_nul(copy, args_len, argv, TOOL_MAX_ARGS) > 0 && pipe2(o, O_CLOEXEC) == 0 && pipe2(e, O_CLOEXEC) == 0 &&
        fcntl(o[0], F_SETFL, O_NONBLOCK) == 0 && fcntl(e[0], F_SETFL, O_NONBLOCK) == 0)
        rc = spawn_tool(&pid, argv, env, dir, o[1], e[1]);
    free(copy);
    if (o[1] >= 0) close(o[1]);
    if (e[1] >= 0) close(e[1]);

    int status = 0, result = rc == ENOENT ? TOOL_MISSING : TOOL_FAULT;
    uint64_t end = now_ms() + timeout_ms;
    while (rc == 0) {
        struct pollfd fds[2] = {{o[0], POLLIN, 0}, {e[0], POLLIN, 0}};
        // The exit is polled, since a tool may close its outputs and stay, or leave them to a child.
        poll(fds, 2, 20);
        pid_t done = waitpid(pid, &status, WNOHANG);
        int too_long = read_tool(&o[0], out, out_cap, out_len, 0);
        read_tool(&e[0], err, err_cap, err_len, 1);
        if (done == pid) {
            result = too_long ? TOOL_TOO_LONG : WIFEXITED(status) ? WEXITSTATUS(status) : 128 + WTERMSIG(status);
            break;
        }
        if (too_long || now_ms() >= end || (done < 0 && errno != EINTR)) {
            result = too_long ? TOOL_TOO_LONG : done < 0 ? TOOL_FAULT : TOOL_TIMEOUT;
            kill(-pid, SIGKILL);
            while (waitpid(pid, &status, 0) < 0 && errno == EINTR) {}
            break;
        }
    }
    if (o[0] >= 0) close(o[0]);
    if (e[0] >= 0) close(e[0]);
    return result;
}
