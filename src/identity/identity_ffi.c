#include <dlfcn.h>
#include <errno.h>
#include <iconv.h>
#include <pthread.h>
#include <stddef.h>
#include <stdint.h>
#include <string.h>

typedef const void *(*evp_sha256_fn)(void);
typedef unsigned char *(*hmac_fn)(const void *evp_md,
                                  const void *key, int key_len,
                                  const unsigned char *d, size_t n,
                                  unsigned char *md, unsigned int *md_len);
typedef unsigned char *(*sha256_fn)(const unsigned char *d, size_t n, unsigned char *md);
typedef int (*rand_bytes_fn)(unsigned char *buf, int num);
typedef int (*crypto_memcmp_fn)(const void *a, const void *b, size_t len);
typedef int (*argon2id_hash_raw_fn)(uint32_t t_cost, uint32_t m_cost, uint32_t parallelism,
                                    const void *pwd, size_t pwdlen,
                                    const void *salt, size_t saltlen,
                                    void *hash, size_t hashlen);

static pthread_once_t g_init_once = PTHREAD_ONCE_INIT;
static int g_init_ok = 0;
static void *g_libcrypto = NULL;
static void *g_libargon2 = NULL;

static evp_sha256_fn p_evp_sha256 = NULL;
static hmac_fn p_hmac = NULL;
static sha256_fn p_sha256 = NULL;
static rand_bytes_fn p_rand_bytes = NULL;
static crypto_memcmp_fn p_crypto_memcmp = NULL;
static argon2id_hash_raw_fn p_argon2id_hash_raw = NULL;

// Limit concurrent Argon2id derivations to 4 at a time, each takes 19 MiB.
static pthread_mutex_t g_argon_mu = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t g_argon_cv = PTHREAD_COND_INITIALIZER;
static int g_argon_active = 0;

static void init_libs(void) {
    g_libcrypto = dlopen("libcrypto.so.3", RTLD_LAZY | RTLD_LOCAL);
    if (!g_libcrypto) {
        return;
    }
    g_libargon2 = dlopen("libargon2.so.1", RTLD_LAZY | RTLD_LOCAL);
    if (!g_libargon2) {
        return;
    }
    p_evp_sha256 = (evp_sha256_fn)dlsym(g_libcrypto, "EVP_sha256");
    p_hmac = (hmac_fn)dlsym(g_libcrypto, "HMAC");
    p_sha256 = (sha256_fn)dlsym(g_libcrypto, "SHA256");
    p_rand_bytes = (rand_bytes_fn)dlsym(g_libcrypto, "RAND_bytes");
    p_crypto_memcmp = (crypto_memcmp_fn)dlsym(g_libcrypto, "CRYPTO_memcmp");
    p_argon2id_hash_raw = (argon2id_hash_raw_fn)dlsym(g_libargon2, "argon2id_hash_raw");

    if (p_evp_sha256 && p_hmac && p_sha256 && p_rand_bytes && p_crypto_memcmp && p_argon2id_hash_raw) {
        g_init_ok = 1;
    }
}

static int ensure_libs(void) {
    pthread_once(&g_init_once, init_libs);
    return g_init_ok ? 0 : -1;
}

static const uint8_t g_empty = 0;

int32_t pabochan_id_hmac_sha256(const uint8_t *key, size_t key_len,
                                const uint8_t *msg, size_t msg_len,
                                uint8_t *out, size_t out_len) {
    if (ensure_libs() != 0) {
        return -1;
    }
    if (!out || out_len != 32) {
        return -2;
    }
    if (key_len > (size_t)0x7fffffff) {
        return -2;
    }
    const uint8_t *k = (key && key_len > 0) ? key : &g_empty;
    const uint8_t *m = (msg && msg_len > 0) ? msg : &g_empty;
    unsigned int md_len = 0;
    if (!p_hmac(p_evp_sha256(), k, (int)key_len, m, msg_len, out, &md_len) || md_len != 32) {
        return -3;
    }
    return 0;
}

int32_t pabochan_id_sha256(const uint8_t *data, size_t data_len,
                           uint8_t *out, size_t out_len) {
    if (ensure_libs() != 0) {
        return -1;
    }
    if (!out || out_len != 32) {
        return -2;
    }
    const uint8_t *d = (data && data_len > 0) ? data : &g_empty;
    if (!p_sha256(d, data_len, out)) {
        return -3;
    }
    return 0;
}

int32_t pabochan_id_rand_bytes(uint8_t *out, size_t out_len) {
    if (ensure_libs() != 0) {
        return -1;
    }
    if (!out || out_len == 0) {
        return 0;
    }
    if (out_len > (size_t)0x7fffffff) {
        return -2;
    }
    return p_rand_bytes(out, (int)out_len) == 1 ? 0 : -3;
}

int32_t pabochan_id_const_eq(const uint8_t *a, size_t a_len,
                             const uint8_t *b, size_t b_len) {
    if (ensure_libs() != 0) {
        return -1;
    }
    if (a_len != b_len) {
        return 0;
    }
    if (a_len == 0) {
        return 1;
    }
    const uint8_t *pa = a ? a : &g_empty;
    const uint8_t *pb = b ? b : &g_empty;
    return p_crypto_memcmp(pa, pb, a_len) == 0 ? 1 : 0;
}

int32_t pabochan_id_argon2id(const uint8_t *pwd, size_t pwd_len,
                             const uint8_t *salt, size_t salt_len,
                             uint8_t *out, size_t out_len) {
    if (ensure_libs() != 0) {
        return -1;
    }
    if (!out || out_len != 32 || salt_len < 8) {
        return -2;
    }
    const uint8_t *p = (pwd && pwd_len > 0) ? pwd : &g_empty;
    const uint8_t *s = (salt && salt_len > 0) ? salt : &g_empty;

    pthread_mutex_lock(&g_argon_mu);
    while (g_argon_active >= 4) {
        pthread_cond_wait(&g_argon_cv, &g_argon_mu);
    }
    g_argon_active++;
    pthread_mutex_unlock(&g_argon_mu);

    // Stored passwords use these parameters: t=2, m=19456 KiB, p=1, key=32.
    int rc = p_argon2id_hash_raw(2, 19456, 1, p, pwd_len, s, salt_len, out, out_len);

    pthread_mutex_lock(&g_argon_mu);
    g_argon_active--;
    pthread_cond_signal(&g_argon_cv);
    pthread_mutex_unlock(&g_argon_mu);

    return rc == 0 ? 0 : -3;
}

static size_t utf8_char_len(const uint8_t *p, size_t rem) {
    if (rem == 0) {
        return 0;
    }
    uint8_t b = p[0];
    if (b < 0x80) {
        return 1;
    }
    if ((b & 0xe0) == 0xc0 && rem >= 2) {
        return 2;
    }
    if ((b & 0xf0) == 0xe0 && rem >= 3) {
        return 3;
    }
    if ((b & 0xf8) == 0xf0 && rem >= 4) {
        return 4;
    }
    return 1;
}

// Converts UTF-8 to Shift-JIS, replacing unsupported runes with 0x1a, as stored tripcodes expect.
int32_t pabochan_id_utf8_to_sjis(const uint8_t *in, size_t in_len,
                                 uint8_t *out, size_t out_cap,
                                 uint64_t *written) {
    if (!written) {
        return -2;
    }
    *written = 0;
    if (in_len == 0) {
        return 0;
    }
    if (!in || !out) {
        return -2;
    }
    iconv_t cd = iconv_open("SHIFT_JIS", "UTF-8");
    if (cd == (iconv_t)-1) {
        return -1;
    }

    char *in_ptr = (char *)in;
    size_t in_left = in_len;
    char *out_ptr = (char *)out;
    size_t out_left = out_cap;
    int status = 0;

    while (in_left > 0) {
        size_t res = iconv(cd, &in_ptr, &in_left, &out_ptr, &out_left);
        if (res != (size_t)-1) {
            break;
        }
        if (errno == EILSEQ) {
            if (out_left == 0) {
                status = -4;
                break;
            }
            *out_ptr++ = 0x1a;
            out_left--;
            size_t step = utf8_char_len((const uint8_t *)in_ptr, in_left);
            in_ptr += step;
            in_left -= step;
        } else if (errno == E2BIG) {
            status = -4;
            break;
        } else {
            status = -3;
            break;
        }
    }

    iconv_close(cd);
    if (status == 0) {
        *written = (uint64_t)(out_cap - out_left);
    }
    return status;
}
