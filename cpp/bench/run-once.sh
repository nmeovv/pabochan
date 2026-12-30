#!/bin/sh
# Lab container: one load run against a freshly started Go server.
pkill -x chan; while pgrep -x chan >/dev/null; do sleep 0.2; done
sh /bench/start-go.sh 18931 >/work/go.log 2>&1 &
until curl -fs -o /dev/null http://127.0.0.1:18931/healthz; do sleep 0.2; done
sleep 1
/work/load 18931 3 32 / /b/ /b/9500 /k/1300 /releases/ '/b/?page=2' /static/app.css
