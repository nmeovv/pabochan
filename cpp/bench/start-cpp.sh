#!/bin/sh
# Runs inside the build container: start-cpp.sh release|asan [GZIP_LEVEL] [parts|whole]. Same site settings as run-go.sh.
export GZIP_LEVEL=${2:-3} PAGE_CACHE=${3:-parts} SECRET=0123456789012345678901234567890123456789 BASE_URL=http://127.0.0.1:18930
exec /build/$1/src/pabochan --config /project/configs/static_config.yaml
