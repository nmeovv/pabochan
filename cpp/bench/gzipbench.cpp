// gzipbench FILE...: gzip size and time per call on one core, for zlib and libdeflate levels.
#include <chrono>
#include <cstdio>
#include <fstream>
#include <iterator>
#include <string>
#include <vector>
#include <libdeflate.h>
#include <zlib.h>
template <class F> void run(const char* name, int level, const std::string& in, F f) {
    using C = std::chrono::steady_clock;
    size_t size = f(); double best = 1e9;
    for (int round = 0; round < 5; ++round) {
        int n = 0; auto t = C::now();
        while (C::now() - t < std::chrono::milliseconds(40)) { f(); ++n; }
        best = std::min(best, std::chrono::duration<double, std::micro>(C::now() - t).count() / n);
    }
    std::printf("  %-10s %d  %6zu bytes %7.0f us\n", name, level, size, best);
}
int main(int argc, char** argv) {
    for (int i = 1; i < argc; ++i) {
        std::ifstream f(argv[i], std::ios::binary);
        std::string in((std::istreambuf_iterator<char>(f)), {});
        std::vector<unsigned char> out(in.size() + 1024);
        std::printf("%s %zu bytes\n", argv[i], in.size());
        for (int l : {1, 3, 5, 6}) {
            z_stream s{}; deflateInit2(&s, l, Z_DEFLATED, 31, 8, Z_DEFAULT_STRATEGY);
            run("zlib", l, in, [&] { deflateReset(&s); s.next_in = (Bytef*)in.data(); s.avail_in = in.size(); s.next_out = out.data(); s.avail_out = out.size(); deflate(&s, Z_FINISH); return (size_t)s.total_out; });
            deflateEnd(&s);
        }
        for (int l : {1, 2, 3, 4, 5, 6}) {
            auto* c = libdeflate_alloc_compressor(l);
            run("libdeflate", l, in, [&] { return libdeflate_gzip_compress(c, in.data(), in.size(), out.data(), out.size()); });
            libdeflate_free_compressor(c);
        }
    }
}
