#!/bin/zsh
# Mac host: three rounds of Go and C++ (shared parts or whole pages cached, gzip 3 or 1) in rotating order. Only the measured server runs. About 7 minutes.
cd ${0:h}; mkdir -p results/final
others() { top -l 2 -n 40 -s 1 -stats cpu,command | awk '/^Processes/{n++; t=0} /^%CPU/{t=1; next} n==2 && t && $1+0>0 && $2!~/com.apple.Virt/ && $2!="top" {s+=$1} END{printf "%d", s}' }
stop_all() {
  docker exec pabochan-lab sh -c 'pkill -x chan; pkill -TERM -x pabochan; while pgrep -x chan >/dev/null || pgrep -x pabochan >/dev/null; do sleep 0.2; done'
}
measure() {  # name round
  stop_all
  case $1 in
    go) port=18931; docker exec -d pabochan-lab sh -c 'sh /bench/start-go.sh 18931 >/work/go.log 2>&1' ;;
    cpp*) port=18932; docker exec -d pabochan-build sh /project/bench/start-cpp.sh release ${1#cpp} parts ;;
    whole*) port=18932; docker exec -d pabochan-build sh /project/bench/start-cpp.sh release ${1#whole} whole ;;
  esac
  docker exec pabochan-lab sh -c "until curl -fs -o /dev/null http://127.0.0.1:$port/healthz; do sleep 0.2; done; sleep 1"
  for i in {1..12}; do o=$(others); (( o < 100 )) && break; sleep 1; done
  docker exec pabochan-lab /work/load $port 3 32 / /b/ /b/9500 /k/1300 /releases/ '/b/?page=2' /static/app.css > results/final/$1-$2.txt &
  sleep 5; d1=$(others); sleep 6; d2=$(others); wait
  echo "$1 round $2: other CPU before $o%, during $d1% $d2%"
}
for r in ${@:-1 2 3}; do
  case $r in 1) l=(go cpp3 whole3 cpp1 whole1);; 2) l=(whole3 whole1 go cpp3 cpp1);; *) l=(cpp1 cpp3 whole1 whole3 go);; esac
  for n in $l; do measure $n $r; done
done
