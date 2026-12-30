#!/bin/sh
# Build container: configure MODE (release|asan) and build the userver libraries.
set -e
case $1 in
  release) set -- release -DCMAKE_BUILD_TYPE=Release ;;
  asan) set -- asan -DCMAKE_BUILD_TYPE=Debug '-DUSERVER_SANITIZE=ub addr' ;;
  *) echo 'usage: build-userver.sh release|asan'; exit 2 ;;
esac
mode=$1; shift
cmake -S /project -B /build/$mode -GNinja -DPABOCHAN_APP=OFF "$@"
nice ninja -C /build/$mode -j4 userver-core userver-postgresql
