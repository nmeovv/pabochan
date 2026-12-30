#!/bin/sh
# Writes the cases with Go and renders them in C++, plain and with sanitizers. Run on the host.
set -eu
cd "$(dirname "$0")"
copy=/work/view-check
docker exec pabochan-lab sh -c "mkdir -p $copy && cp -r /src/. $copy/ && cd $copy && go tool templ generate >/dev/null 2>&1"
docker cp -q fixtures_test.go pabochan-lab:$copy/internal/web/view/fixtures_test.go
docker exec -e VIEW_CASES=$copy/cases.bin -w $copy pabochan-lab go test -p 2 -count=1 -v -run TestWriteCases ./internal/web/view
docker exec pabochan-lab cat $copy/cases.bin | docker exec -i pabochan-build sh -c 'cat > /tmp/view-cases.bin'
docker exec pabochan-build make -s -j2 -f /project/bench/view/Makefile

check() { echo "== $1"; docker exec -e ASAN_OPTIONS="$2" pabochan-build timeout 60 /tmp/view-build/$3/compare /tmp/view-cases.bin $4; }
check "plain" "" plain ""
check "sanitizers, all cases" detect_stack_use_after_return=0 san ""
# The stack-use-after-return check is more than a hundred times slower here, so it takes every 17th case.
check "sanitizers with stack-use-after-return, every 17th case" detect_stack_use_after_return=1 san 17
