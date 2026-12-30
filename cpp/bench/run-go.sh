#!/bin/sh
# Starts the Go server from the root of a pabochan clone: run-go.sh PORT. Change DATABASE_URL to your database.
export ADDR=127.0.0.1:$1 SECRET=0123456789012345678901234567890123456789 DATA_DIR=./bench-data BASE_URL=http://127.0.0.1:18930
export DATABASE_URL="${DATABASE_URL:-postgres://postgres:bench@127.0.0.1:5441/postgres?sslmode=disable}"
# The release calendar must not download anything during the measurements.
export HTTPS_PROXY=http://127.0.0.1:9
exec ./chan
