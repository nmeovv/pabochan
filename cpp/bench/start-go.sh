#!/bin/sh
# Runs inside the lab container: build once from the read-only checkout, then start the Go server on PORT.
set -e
PORT=${1:-18931}
if [ ! -x /work/pabochan/chan ]; then
  git config --global --add safe.directory '*'
  git clone -q /src /work/pabochan
  cd /work/pabochan
  git checkout -q 1b97d1902098e8f7075efb5ed4cba17a11dc4cd6
  make build
fi
[ -x /work/load ] || (cd /work && cp /bench/load.go . && go build -o load load.go)
cd /work/pabochan
export DATABASE_URL='postgres://postgres:bench@127.0.0.1:5432/postgres?sslmode=disable'
exec sh /bench/run-go.sh "$PORT"
