#!/usr/bin/env python3
"""headers.py GO_PORT CPP_PORT PATH...: compares status, every header except Date, and the unpacked body, with and without gzip."""
import sys,http.client,gzip
a,b,*paths=sys.argv[1:]
def get(port,p,enc,method='GET'):
    c=http.client.HTTPConnection('127.0.0.1',int(port),timeout=8)
    c.request(method,p,headers={'Accept-Encoding':enc}); r=c.getresponse(); d=r.read()
    h={k.lower():v for k,v in r.getheaders() if k.lower()!='date'}
    if h.get('content-encoding')=='gzip': d=gzip.decompress(d)
    return r.status,h,d
bad=0
for p in paths:
    for enc in ('identity','gzip'):
        x,y=get(a,p,enc),get(b,p,enc); out=[]
        if x[0]!=y[0]: out.append(f'status {x[0]} != {y[0]}')
        out+=[f'{k}: {x[1].get(k)!r} != {y[1].get(k)!r}' for k in sorted(x[1].keys()|y[1].keys()) if x[1].get(k)!=y[1].get(k)]
        if x[2]!=y[2]: out.append(f'body differs: {len(x[2])} and {len(y[2])} bytes')
        bad+=bool(out); print('DIFF' if out else 'same',enc,p,*('\n   '+o for o in out))
sys.exit(bad>0)
