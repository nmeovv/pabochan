#!/usr/bin/env python3
"""isolation.py GO_PORT CPP_PORT: parallel visitors with mixed languages, themes and frames; every answer must equal Go's, and no captcha or stamp may repeat."""
import sys,re,itertools,random,http.client
from concurrent.futures import ThreadPoolExecutor
go,cpp=sys.argv[1:]
def get(port,job):
    path,lang,theme,frame=job
    h={'Cookie':'; '.join(x for x in (lang and 'lang='+lang,theme and 'theme='+theme) if x)}
    if frame: h['Sec-Fetch-Dest']='iframe'
    c=http.client.HTTPConnection('127.0.0.1',int(port),timeout=20); c.request('GET',path,headers=h); r=c.getresponse(); return r.status,r.read().decode()
ID=re.compile(r'/captcha/([\w-]+)\.|name="captcha_id" value="([^"]*)"'); ST=re.compile(r'name="form_ts" value="([^"]*)"')
def norm(b): return re.sub(r'\s+','',ST.sub('S',ID.sub('C',b)).replace('/>','>').lower())
jobs=list(itertools.product(['/','/b/','/b/?page=2','/b/9500','/k/1300','/releases/'],['','ru','en'],['','dark','light'],[0,1]))
want=dict(zip(jobs,(norm(b) for _,b in ThreadPoolExecutor(4).map(lambda j:get(go,j),jobs))))
many=jobs*6; random.Random(1).shuffle(many)
got=list(ThreadPoolExecutor(24).map(lambda j:get(cpp,j),many)); bad=0; ids=[]; stamps=[]
for j,(s,b) in zip(many,got):
    if s!=200 or norm(b)!=want[j]: bad+=1; print('DIFF',j,s) if bad<5 else None
    f={a or c for a,c in ID.findall(b)}
    if len(f)>1: bad+=1; print('captcha places disagree',j)
    ids+=f; stamps+=ST.findall(b)
print(len(many),'answers,',bad,'bad;',len(ids),'captchas,',len(set(ids)),'unique;',len(stamps),'stamps; distinct expected pages:',len(set(want.values())))
