#!/usr/bin/env python3
"""compare.py GO_PORT YOUR_PORT PATH... : (COOKIE='lang=ru' optional) compare status, key headers and normalized HTML of both servers."""
import os,sys,re,difflib,http.client
from concurrent.futures import ThreadPoolExecutor
go,bl,*paths=sys.argv[1:]
def get(port,path):
    c=http.client.HTTPConnection('127.0.0.1',int(port),timeout=8); c.request('GET',path,headers={'Cookie':os.environ.get('COOKIE','')}); r=c.getresponse(); b=r.read().decode('utf-8','replace')
    h={k.lower():v for k,v in r.getheaders()}
    return r.status,{k:h.get(k) for k in('content-type','location','cache-control','content-security-policy')},b
def norm(b):
    b=re.sub(r'\s*/>','>',b); b=re.sub(r'name="form_ts" value="[^"]*"','name="form_ts" value=""',b)
    b=re.sub(r'(captcha/)[\w-]+|(name="captcha_id" value=")[^"]*',r'\1\2',b)
    b=re.sub(r'\s+',' ',b); b=re.sub(r'> <','><',b); b=re.sub(r'(?i)<!doctype','<!doctype',b)
    return b.replace('><','>\n<').split('\n')
bad=0
def one(p): return p,get(go,p),get(bl,p)
for p,a,b in ThreadPoolExecutor(8).map(one,paths):
    d=[]
    if a[0]!=b[0]: d.append(f'status {a[0]} != {b[0]}')
    d+=[f'{k}: {a[1][k]} != {b[1][k]}' for k in a[1] if a[1][k]!=b[1][k]]
    d+=[l[:300] for l in difflib.unified_diff(norm(a[2]),norm(b[2]),'go','yours',lineterm='',n=0)]
    print(('DIFF ' if d else 'same ')+p); print('\n'.join('  '+x for x in d[:40])) if d else None; bad+=bool(d)
sys.exit(bad>0)
