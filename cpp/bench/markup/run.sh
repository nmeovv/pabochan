#!/bin/sh
# Compares the C++ markup and translations with Go. Needs the three pabochan containers.
# Usage: run.sh [go|cpp]. "go" writes the inputs and the Go results, "cpp" builds and compares, no argument does both.
set -eu
lab=/work/markup-check

go_side() {
    docker exec pabochan-lab sh -c "rm -rf $lab && mkdir -p $lab/out && cp -r /src $lab/go && cp /bench/markup/dump_test.go $lab/go/internal/web/view/ && cd $lab/go && go tool templ generate 2>&1 | tail -1"
    docker exec pabochan-bench psql -U postgres -At -v ON_ERROR_STOP=1 -c "
        SELECT json_build_object('Board', t.board, 'Thread', p.thread_id, 'Body', p.body, 'Rolls', p.rolls, 'Links', (
            SELECT coalesce(json_agg(json_build_object('PostID', o.id, 'ThreadID', o.thread_id, 'Board', ot.board)), '[]')
            FROM post_links l JOIN posts o ON o.id = l.target JOIN threads ot ON ot.id = o.thread_id WHERE l.source = p.id))
        FROM posts p JOIN threads t ON t.id = p.thread_id ORDER BY p.id" |
        docker exec -i pabochan-lab sh -c "cat > $lab/out/posts.jsonl"
    docker exec -e CHECK_DIR=$lab/out pabochan-lab sh -c "cd $lab/go && go test -p 2 -parallel 2 -count=1 -run '^TestDump\$' ./internal/web/view -v > $lab/test.log 2>&1 || { cat $lab/test.log; exit 1; }; grep -E 'inputs|texts|^ok' $lab/test.log"
}

cpp_side() {
    docker exec pabochan-build sh -c "rm -rf /tmp/markup-check && mkdir -p /tmp/markup-check"
    docker exec pabochan-lab tar -C $lab/out -cf - . | docker exec -i pabochan-build tar -C /tmp/markup-check -xf -
    docker exec -i pabochan-build sh -s <<'END'
set -eu
cd /tmp/markup-check
sources="/project/bench/markup/dump.cpp /project/src/markup/markup.cpp /project/src/markup/url.cpp /project/src/markup/utf8.cpp /project/src/i18n/i18n.cpp"
flags="-std=c++20 -Wall -Wextra -Wpedantic -Werror -I/project/src"
g++ $flags -O2 -o plain $sources & first=$!
g++ $flags -O1 -g -D_GLIBCXX_ASSERTIONS -fsanitize=address,undefined -fno-sanitize-recover=all -o sanitized $sources & second=$!
wait $first; wait $second
# Arguments: program, set, use-after-return check (about 80 times slower, so the big sets skip it), max cases.
cat > one.sh <<'ONE'
started=$(date +%s); mode=cases; [ $2 = i18n ] && mode=i18n
out=$2.$1$3.txt
ASAN_OPTIONS=detect_stack_use_after_return=$3 ./$1 $mode ${4:-} < $2.in > $out || { echo "$*: FAILED"; exit 1; }
if [ -n "${4:-}" ]; then
    [ $(wc -l < $out) = $(($4 * 9)) ] && cmp -n $(stat -c %s $out) $2.go.txt $out || { echo "$*: DIFFERENT"; exit 1; }
else
    cmp $2.go.txt $out || { echo "$*: DIFFERENT"; exit 1; }
fi
echo "$*: same, $(wc -l < $out) lines, $(($(date +%s) - started)) s"
ONE
xargs -P 2 -L 1 sh one.sh <<'RUNS'
sanitized generated 0
sanitized db 1
sanitized known 0
sanitized generated 1 5000
sanitized i18n 1
plain generated 0
plain known 0
plain db 0
plain i18n 0
RUNS
./plain time < db.in
END
}

case "${1:-all}" in
    go) go_side ;;
    cpp) cpp_side ;;
    all) go_side; cpp_side ;;
    *) echo "usage: run.sh [go|cpp]" >&2; exit 2 ;;
esac
