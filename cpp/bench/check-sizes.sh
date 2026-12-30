#!/bin/sh
# Prints status, uncompressed and gzip sizes per page and saves the HTML to /bench/reference/go.
PORT=${1:-18931}; OUT=/bench/reference/${2:-go}; mkdir -p "$OUT"
for p in / /b/ '/b/?page=2' /b/9500 /k/1300 /releases/ /static/app.css; do
  f=$OUT/$(echo "$p" | sed 's/^\/$/home/; s/[\/?=]/_/g')
  code=$(curl -s -D "$f.headers" -o "$f.body" -w '%{http_code}' "http://127.0.0.1:$PORT$p")
  gz=$(curl -s -H 'Accept-Encoding: gzip' "http://127.0.0.1:$PORT$p" | wc -c)
  printf '%-18s %s raw %7d gzip %6d\n' "$p" "$code" "$(wc -c < "$f.body")" "$gz"
done
