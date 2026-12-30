#!/bin/zsh
# Mac host: RUNS measured runs. Waits up to 45 s for a calm machine and logs CPU used by everything except the VM (100 = one core).
cd ${0:h}
others() { top -l 2 -n 40 -s 1 -stats cpu,command | awk '/^Processes/{n++; t=0} /^%CPU/{t=1; next} n==2 && t && $1+0>0 && $2!~/com.apple.Virt/ && $2!="top" {s+=$1} END{printf "%d", s}' }
for run in ${@:-1 2 3}; do
  for i in {1..15}; do o=$(others); (( o < 100 )) && break; sleep 1; done
  echo "run $run: other CPU before ${o}%"
  docker exec pabochan-lab sh /bench/run-once.sh > results/go-$run.txt &
  for k in 1 2 3 4; do sleep 4; printf ' during %s%%' $(others); done; echo
  wait
done
