#!/usr/bin/env python3
"""make-results.py DIR VARIANT OUT.html [notes.json]: Go against one C++ variant (cpp3, cpp1, whole3, whole1) from DIR/*.txt.
notes["relative"] adds a second chart: each series against the Go run in its own folder."""
import glob, html, json, re, statistics as st, sys
folder, variant, out = sys.argv[1:4]
notes = json.load(open(sys.argv[4])) if len(sys.argv) > 4 else {}
LINE = re.compile(r'\d+ (\S+)\s+(\d+) req/s p50 (\S+) p99 (\S+) ms cpu (\d+) us/req bad (-?\d+)')
NAMES = {'/': 'Home page', '/b/': 'Board', '/b/?page=2': 'Board, page 2', '/b/9500': 'Thread', '/k/1300': 'Very long thread',
         '/releases/': 'Release calendar', '/static/app.css': 'Stylesheet'}
def load(name, folder=folder):
    rows, mem = {}, []
    for f in sorted(glob.glob(f'{folder}/{name}-*.txt')):
        for l in open(f):
            if m := LINE.match(l): rows.setdefault(m[1], []).append([float(x) for x in m.groups()[1:]])
            elif m := re.match(r'\d+ after .*VmRSS: (\d+)', l): mem.append(int(m[1]) / 1024)
    return {p: [st.median(c) for c in zip(*v)] for p, v in rows.items()}, st.median(mem)
e = html.escape
(go, go_mem), (cpp, cpp_mem) = load('go'), load(variant)
pages = [p for p in NAMES if p in go]
top = max(max(go[p][0], cpp[p][0]) for p in pages)

def verdict(p):
    r = cpp[p][0] / go[p][0]
    if 0.95 <= r <= 1.05: return 'about the same', 'even'
    return (f'{r:.1f}× faster', 'up') if r > 1 else (f'{1/r:.1f}× slower', 'down')

W, L, V, TOP, bar, gap, band = 1100, 170, 150, 6, 20, 2, 66
H = TOP + band * len(pages)
plot = W - L - V - 70
s = [f'<svg viewBox="0 0 {W} {H}" role="img" aria-label="Requests per second for each page, Go and C++">']
for i, p in enumerate(pages):
    y0 = TOP + i * band + 12
    if i: s.append(f'<line class="grid" x1="0" x2="{W}" y1="{TOP + i * band}" y2="{TOP + i * band}"/>')
    s.append(f'<text class="page" x="0" y="{y0+17}">{e(NAMES[p])}</text><text class="path" x="0" y="{y0+34}">{e(p)}</text>')
    for j, (name, d, c) in enumerate((('Go', go, '--series-1'), ('C++', cpp, '--series-2'))):
        w, y = max(5, plot * d[p][0] / top), y0 + j * (bar + gap)
        tip = json.dumps({'r': f'{d[p][0]:,.0f} requests/s', 'n': name, 'c': c, 't': [NAMES[p], f'slowest 1%: over {d[p][2]:.1f} ms', f'server CPU: {d[p][3]:.0f} µs per request']})
        s.append(f'<g class="mark" tabindex="0" data-tip="{e(tip)}"><rect x="{L}" y="{y-1}" width="{plot+70}" height="{bar+2}" fill="transparent"/>'
                 f'<path fill="var({c})" d="M{L},{y}h{w-4:.1f}a4,4 0 0 1 4,4v{bar-8}a4,4 0 0 1 -4,4h{-(w-4):.1f}z"/><text class="val" x="{L+w+8:.1f}" y="{y+bar-5}">{d[p][0]:,.0f}</text></g>')
    text, kind = verdict(p)
    s.append(f'<text class="verdict {kind}" x="{W}" y="{y0+27}" text-anchor="end">{e(text)}</text>')
s.append(f'<line class="base" x1="{L}" x2="{L}" y1="{TOP}" y2="{H}"/></svg>')

def relative(cfg):
    series = [(x['name'], x['color'], load(x['variant'], x['dir'])[0], load('go', x['dir'])[0]) for x in cfg['series']]
    best = max(d[p][0] / g[p][0] for _, _, d, g in series for p in pages)
    top, plot = TOP + 22, W - L - 70
    H, one = top + band * len(pages), L + plot / best
    s = [f'<svg viewBox="0 0 {W} {H}" role="img" aria-label="Speed compared with Go for each page">']
    for i, p in enumerate(pages):
        y0 = top + i * band + 12
        if i: s.append(f'<line class="grid" x1="0" x2="{W}" y1="{top + i * band}" y2="{top + i * band}"/>')
        s.append(f'<text class="page" x="0" y="{y0+17}">{e(NAMES[p])}</text><text class="path" x="0" y="{y0+34}">{e(p)}</text>')
        for j, (name, c, d, g) in enumerate(series):
            r, y = d[p][0] / g[p][0], y0 + j * (bar + gap)
            w = max(5, plot * r / best)
            tip = json.dumps({'r': f'{r:.2f}× Go', 'n': name, 'c': c, 't': [NAMES[p], f'{name}: {d[p][0]:,.0f} requests/s', f'Go on the same machine: {g[p][0]:,.0f} requests/s']})
            s.append(f'<g class="mark" tabindex="0" data-tip="{e(tip)}"><rect x="{L}" y="{y-1}" width="{plot+70}" height="{bar+2}" fill="transparent"/>'
                     f'<path fill="var({c})" d="M{L},{y}h{w-4:.1f}a4,4 0 0 1 4,4v{bar-8}a4,4 0 0 1 -4,4h{-(w-4):.1f}z"/><text class="val" x="{L+w+8:.1f}" y="{y+bar-5}">{r:.1f}×</text></g>')
    s.append(f'<line class="base" x1="{L}" x2="{L}" y1="{top}" y2="{H}"/><line class="ref" x1="{one:.1f}" x2="{one:.1f}" y1="{top}" y2="{H}"/>'
             f'<text class="reflabel" x="{one:.1f}" y="{top-7}" text-anchor="middle">Go = 1×</text></svg>')
    legend = ''.join(f'<span><i style="background:var({c})"></i>{e(n)}</span>' for n, c, _, _ in series)
    items = ''.join(f'<li>{e(x)}</li>' for x in cfg['notes'])
    return (f'<section class="card second"><div class="head"><h2>{e(cfg["title"])} <small>{e(cfg["small"])}</small></h2><div class="legend">{legend}</div></div>'
            f'{"".join(s)}</section><ul>{items}</ul>')

points = ''.join(f'<li>{e(x)}</li>' for x in notes.get('notes', []))
dark = 'color-scheme:dark;--plane:#0b0b0b;--surface-1:#191919;--text-primary:#efefef;--text-secondary:#9c9c9c;--grid:#303030;--axis:#474747;--border:rgba(255,255,255,.1);--series-1:#338ced;--series-2:#e76624;--series-3:#00a888'
page = f'''<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Go and C++ compared</title><style>
.viz-root{{color-scheme:light;--plane:#f9f9f9;--surface-1:#fff;--text-primary:#191919;--text-secondary:#666;--grid:#e7e7e7;--axis:#c2c2c2;--border:rgba(11,11,11,.1);--series-1:#257de0;--series-2:#f47230;--series-3:#00b894}}
@media(prefers-color-scheme:dark){{:root:where(:not([data-theme="light"])) .viz-root{{{dark}}}}}
:root[data-theme="dark"] .viz-root{{{dark}}}
*{{box-sizing:border-box}}body{{margin:0;background:var(--plane);color:var(--text-primary);font:16px/1.5 system-ui,-apple-system,"Segoe UI",sans-serif}}
main{{max-width:1200px;margin:auto;padding:36px 28px}}h1{{font-size:32px;line-height:1.2;margin:0 0 8px}}.lead{{color:var(--text-secondary);margin:0 0 22px;max-width:56em}}
.card{{background:var(--surface-1);border:1px solid var(--border);border-radius:10px;padding:18px 22px;overflow-x:auto}}.head{{display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:6px 24px;margin-bottom:8px}}h2{{font-size:18px;margin:0}}h2 small{{font-weight:400;font-size:14px;color:var(--text-secondary);margin-left:6px}}
.legend{{display:flex;gap:20px;font-size:15px}}.legend i{{display:inline-block;width:13px;height:13px;border-radius:3px;margin-right:7px;vertical-align:-1px}}
svg{{width:100%;min-width:720px;height:auto;display:block}}svg text{{fill:var(--text-primary)}}.page{{font-size:16px;font-weight:600}}svg .path{{font-size:13px;fill:var(--text-secondary)}}.val{{font-size:14px}}.verdict{{font-size:18px;font-weight:600}}svg .even{{fill:var(--text-secondary);font-weight:400}}
.grid{{stroke:var(--grid)}}.base{{stroke:var(--axis)}}.ref{{stroke:var(--text-primary);stroke-width:1.5;stroke-dasharray:4 4;pointer-events:none}}svg .reflabel{{font-size:14px;fill:var(--text-secondary)}}.second{{margin-top:28px}}.mark{{outline:none}}.mark:hover path,.mark:focus path{{filter:brightness(1.12)}}
ul{{margin:16px 0 0;padding-left:20px}}li{{margin:4px 0}}footer{{color:var(--text-secondary);font-size:13px;margin-top:16px}}
#tip{{position:fixed;display:none;pointer-events:none;background:var(--surface-1);border:1px solid var(--border);border-radius:8px;box-shadow:0 4px 16px rgba(0,0,0,.15);padding:9px 12px;font-size:13px;z-index:2}}#tip b{{display:block;font-size:15px}}#tip div{{color:var(--text-secondary)}}#tip i{{display:inline-block;width:14px;height:3px;margin-right:6px;vertical-align:4px}}
</style></head><body class="viz-root"><main><h1>{e(notes.get("title", "Go and C++ compared"))}</h1><p class="lead">{e(notes.get("lead", ""))}</p>
<section class="card"><div class="head"><h2>Requests per second <small>longer bar is better</small></h2><div class="legend"><span><i style="background:var(--series-1)"></i>Go</span><span><i style="background:var(--series-2)"></i>C++</span></div></div>{"".join(s)}</section>
<ul><li>Memory after the load: {go_mem:.0f} MB for Go, {cpp_mem:.0f} MB for C++.</li>{points}</ul>{relative(notes["relative"]) if "relative" in notes else ""}<footer>{e(notes.get("footer", ""))}</footer></main><div id="tip"></div><script>
const tip=document.getElementById('tip');function show(el,x,y){{const d=JSON.parse(el.dataset.tip);tip.replaceChildren();const add=(t,s,k)=>{{const n=document.createElement(t);if(k){{const i=document.createElement('i');i.style.background='var('+k+')';n.append(i)}}n.append(s);tip.append(n)}};add('b',d.r);add('div',d.n,d.c);d.t.forEach(s=>add('div',s));tip.style.display='block';tip.style.left=Math.min(x+14,innerWidth-tip.offsetWidth-8)+'px';tip.style.top=Math.min(y+14,innerHeight-tip.offsetHeight-8)+'px'}}
document.querySelectorAll('.mark').forEach(m=>{{m.onpointermove=e=>show(m,e.clientX,e.clientY);m.onpointerleave=m.onblur=()=>tip.style.display='none';m.onfocus=()=>{{const r=m.getBoundingClientRect();show(m,r.left+150,r.bottom)}}}})</script></body></html>'''
open(out, 'w').write(page)
