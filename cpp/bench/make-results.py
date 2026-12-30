#!/usr/bin/env python3
"""make-results.py NOTES.json OUT.html: one chart of several servers, each divided by the Go run in its own folder (another folder can be another machine)."""
import glob, html, json, os, re, statistics as st, sys
here = os.path.dirname(os.path.abspath(__file__))
notes = json.load(open(sys.argv[1]))
e = html.escape
LINE = re.compile(r'\d+ (\S+)\s+(\d+) req/s p50 (\S+) p99 (\S+) ms cpu (\d+) us/req')
NAMES = {'/': 'Home page', '/b/': 'Board', '/b/?page=2': 'Board, page 2', '/b/9500': 'Thread', '/k/1300': 'Very long thread',
         '/releases/': 'Release calendar', '/static/app.css': 'Stylesheet'}

def load(folder, name):
    rows, mem = {}, []
    for f in sorted(glob.glob(f'{here}/{folder}/{name}-*.txt')):
        for l in open(f):
            if m := LINE.match(l): rows.setdefault(m[1], []).append([float(x) for x in m.groups()[1:]])
            elif m := re.match(r'\d+ after .*VmRSS: (\d+)', l): mem.append(int(m[1]) / 1024)
    return {p: [st.median(c) for c in zip(*v)] for p, v in rows.items()}, st.median(mem)

W, L, BAR, GAP, PAD = 1100, 175, 19, 2, 13

def chart(rows, series, label, best, digits=1):
    """rows: (name, path, [(ratio, tooltip lines)], indexes of the best series). best: the ratio of the longest bar."""
    band = PAD * 2 + len(series) * (BAR + GAP) - GAP
    plot, height = W - L - 80, band * len(rows)
    one = L + plot / best
    s = [f'<svg viewBox="0 0 {W} {height}" role="img" aria-label="{e(label)}">']
    s.append(f'<line class="ref" x1="{one:.1f}" x2="{one:.1f}" y1="0" y2="{height}"/>')
    for i, (name, path, values, win) in enumerate(rows):
        y0 = i * band + PAD
        mid = y0 + (band - PAD * 2) / 2
        if i: s.append(f'<line class="grid" x1="0" x2="{W}" y1="{i * band}" y2="{i * band}"/>')
        s.append(f'<text class="page" x="0" y="{mid - 2 if path else mid + 5}">{e(name)}</text><text class="path" x="0" y="{mid + 16}">{e(path)}</text>')
        for j, ((ratio, tip), (who, color)) in enumerate(zip(values, series)):
            y, w = y0 + j * (BAR + GAP), plot * ratio / best
            data = json.dumps({'r': f'{ratio:.2f}× Go' if j else 'Go = 1×', 'n': who, 'c': color, 't': [name, *tip]})
            s.append(f'<g class="mark" tabindex="0" data-tip="{e(data)}"><rect x="{L}" y="{y - 1}" width="{W - L}" height="{BAR + 2}" fill="transparent"/>'
                     f'<path fill="var({color})" d="M{L},{y}h{w - 4:.1f}a4,4 0 0 1 4,4v{BAR - 8}a4,4 0 0 1 -4,4h{-(w - 4):.1f}z"/>'
                     f'<text class="val{" win" if j in win else ""}" x="{L + w + 9:.1f}" y="{y + BAR - 4}">{f"{ratio:.{digits}f}×" if j else "1×"}</text></g>')
    s.append(f'<line class="base" x1="{L}" x2="{L}" y1="0" y2="{height}"/></svg>')
    return ''.join(s)

runs = [(x['name'], x['color'], load(x['dir'], x['variant']), load(x['dir'], 'go')) for x in notes['series']]
series = [('Go', '--series-1')] + [(n, c) for n, c, _, _ in runs]
speed = []
for p in NAMES:
    v = [(1, [f'{go[p][0]:,.0f} requests/s next to {n}' for n, _, _, (go, _) in runs])]
    v += [(d[p][0] / go[p][0], [f'{d[p][0]:,.0f} requests/s', f'Go on the same computer: {go[p][0]:,.0f}', f'slowest 1%: over {d[p][2]:.1f} ms']) for _, _, (d, _), (go, _) in runs]
    top = max(r for r, _ in v)
    speed.append((NAMES[p], p, v, [i for i, (r, _) in enumerate(v) if r > top * 0.95]))
v = [(1, [f'{gm:.0f} MB next to {n}' for n, _, _, (_, gm) in runs])]
v += [(m / gm, [f'{m:.0f} MB', f'Go on the same computer: {gm:.0f} MB']) for _, _, (_, m), (_, gm) in runs]
low = min(r for r, _ in v)
memory = [('After the load', '', v, [i for i, (r, _) in enumerate(v) if r < low * 1.05])]
longest = max(r for *_, v, _ in speed for r, _ in v)

legend = ''.join(f'<span><i style="background:var({c})"></i>{e(n)}</span>' for n, c in series)
points = ''.join(f'<li>{e(x)}</li>' for x in notes['notes'])
dark = 'color-scheme:dark;--plane:#0b0b0b;--surface-1:#191919;--text-primary:#efefef;--text-secondary:#9c9c9c;--grid:#303030;--axis:#474747;--border:rgba(255,255,255,.1);--series-1:#338ced;--series-2:#e76624;--series-3:#00a888'
page = f'''<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{e(notes["title"])}</title><style>
.viz-root{{color-scheme:light;--plane:#f9f9f9;--surface-1:#fff;--text-primary:#191919;--text-secondary:#666;--grid:#e7e7e7;--axis:#c2c2c2;--border:rgba(11,11,11,.1);--series-1:#257de0;--series-2:#f47230;--series-3:#00b894}}
@media(prefers-color-scheme:dark){{:root:where(:not([data-theme="light"])) .viz-root{{{dark}}}}}
:root[data-theme="dark"] .viz-root{{{dark}}}
*{{box-sizing:border-box}}body{{margin:0;background:var(--plane);color:var(--text-primary);font:16px/1.5 system-ui,-apple-system,"Segoe UI",sans-serif}}
main{{max-width:1200px;margin:auto;padding:36px 28px}}h1{{font-size:32px;line-height:1.2;margin:0 0 8px}}.lead{{color:var(--text-secondary);margin:0 0 22px;max-width:62em}}
.card{{background:var(--surface-1);border:1px solid var(--border);border-radius:10px;padding:18px 22px;margin-bottom:16px;overflow-x:auto}}.head{{display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:6px 24px;margin-bottom:8px}}h2{{font-size:18px;margin:0}}h2 small{{font-weight:400;font-size:14px;color:var(--text-secondary);margin-left:6px}}
.legend{{display:flex;gap:22px;font-size:16px;font-weight:600}}.legend i{{display:inline-block;width:14px;height:14px;border-radius:3px;margin-right:7px;vertical-align:-1px}}
svg{{width:100%;min-width:720px;height:auto;display:block}}svg text{{fill:var(--text-primary)}}.page{{font-size:16px;font-weight:600}}svg .path{{font-size:13px;fill:var(--text-secondary)}}svg .val{{font-size:15px;fill:var(--text-secondary)}}svg .win{{font-size:17px;font-weight:700;fill:var(--text-primary)}}
.grid{{stroke:var(--grid)}}.base{{stroke:var(--axis)}}.ref{{stroke:var(--axis);stroke-dasharray:4 4}}.mark{{outline:none}}.mark:hover path,.mark:focus path{{filter:brightness(1.12)}}
ul{{margin:16px 0 0;padding-left:20px}}li{{margin:4px 0}}footer{{color:var(--text-secondary);font-size:13px;margin-top:16px}}
#tip{{position:fixed;display:none;pointer-events:none;background:var(--surface-1);border:1px solid var(--border);border-radius:8px;box-shadow:0 4px 16px rgba(0,0,0,.15);padding:9px 12px;font-size:13px;z-index:2}}#tip b{{display:block;font-size:15px}}#tip div{{color:var(--text-secondary)}}#tip i{{display:inline-block;width:14px;height:3px;margin-right:6px;vertical-align:4px}}
</style></head><body class="viz-root"><main><h1>{e(notes["title"])}</h1><p class="lead">{e(notes["lead"])}</p>
<section class="card"><div class="head"><h2>Speed <small>requests per second, Go = 1×, longer is better, fastest in bold</small></h2><div class="legend">{legend}</div></div>{chart(speed, series, "Speed of Go, C++ and Blood for each page", longest)}</section>
<section class="card"><div class="head"><h2>Memory <small>Go = 1×, shorter is better</small></h2></div>{chart(memory, series, "Memory of Go, C++ and Blood", longest, 2)}</section>
<ul>{points}</ul><footer>{e(notes["footer"])}</footer></main><div id="tip"></div><script>
const tip=document.getElementById('tip');function show(el,x,y){{const d=JSON.parse(el.dataset.tip);tip.replaceChildren();const add=(t,s,k)=>{{const n=document.createElement(t);if(k){{const i=document.createElement('i');i.style.background='var('+k+')';n.append(i)}}n.append(s);tip.append(n)}};add('b',d.r);add('div',d.n,d.c);d.t.forEach(s=>add('div',s));tip.style.display='block';tip.style.left=Math.min(x+14,innerWidth-tip.offsetWidth-8)+'px';tip.style.top=Math.min(y+14,innerHeight-tip.offsetHeight-8)+'px'}}
document.querySelectorAll('.mark').forEach(m=>{{m.onpointermove=e=>show(m,e.clientX,e.clientY);m.onpointerleave=m.onblur=()=>tip.style.display='none';m.onfocus=()=>{{const r=m.getBoundingClientRect();show(m,r.left+150,r.bottom)}}}})</script></body></html>'''
open(sys.argv[2], 'w').write(page)
