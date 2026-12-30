#!/bin/sh
# Lab container: compares Go and C++ pages with every cookie set, then all public threads.
cd /bench; P="/ /b/ /b/9500 /k/1300 /releases/ /b/?page=2 /static/app.css"
for c in "" "lang=ru; theme=dark" "lang=en; theme=light" "lang=ru" "theme=dark"; do printf '%-22s ' "[$c]"; COOKIE="$c" python3 compare.py 18931 18932 $P > /tmp/o && echo "7 same" || cat /tmp/o; done
T=$(python3 - <<'P'
import urllib.request as u,re
s=set()
for p in ('/b/','/b/?page=2','/k/'): s|=set(re.findall(r'href="(/[bk]/\d+)"',u.urlopen('http://127.0.0.1:18931'+p).read().decode()))
print(*sorted(s))
P
)
python3 compare.py 18931 18932 $T /k/ '/k/1300?page=1' '/k/1300?page=2' '/k/1300?page=99' '/b/?page=99' '/b/9500?reply=9500' /s/ /nope/ /b/999999 '/releases/?year=2026&month=11' '/releases/?artist=1' '/releases/?month=13' | tee /tmp/o | grep -v '^same' ; grep -c '^same' /tmp/o
