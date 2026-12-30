"""summarize.py FILE...: medians over load runs as a Markdown table."""
import re,statistics as st,sys
rows={};mem=[]
for f in sys.argv[1:]:
    for l in open(f):
        m=re.match(r'\d+ (\S+)\s+(\d+) req/s p50 (\S+) p99 (\S+) ms cpu (\d+) us/req bad (\d+)',l)
        if m: rows.setdefault(m[1],[]).append([float(x) for x in m.groups()[1:]])
        elif ' idle ' in l or ' after ' in l: mem.append((l.split()[1],{k:int(v)/1024 for k,v in re.findall(r'(Vm\w+): (\d+)',l)}))
print('| Page | req/s (all runs) | median req/s | p50 ms | p99 ms | CPU us/req | bad |\n|---|---|---|---|---|---|---|')
for p,r in rows.items():
    a=[st.median(c) for c in zip(*r)]
    print(f"| `{p}` | {', '.join(str(int(x[0])) for x in r)} | {a[0]:.0f} | {a[1]:.2f} | {a[2]:.2f} | {a[3]:.0f} | {max(x[4] for x in r):.0f} |")
for when,key in (('idle','VmRSS'),('after','VmRSS'),('after','VmHWM')):
    print(f"\nMemory {when} {key}: {st.median(m[key] for w,m in mem if w==when):.0f} MB",end='')
print()
