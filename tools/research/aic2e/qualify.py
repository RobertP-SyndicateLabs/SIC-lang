import itertools,copy,json
from collections import Counter
from adapter import *
def cfg(host='codex',arm='off',task='explicit'):
 return dict(mode='synthetic',host=host,version=PINS[host],session='mock-001',arm=arm,task_kind=task,baseline=BASE,model='mock-model',**{k:sha(k) for k in ('config_sha','reference_sha','check_sha','host_sha','skill_sha')})
def values(c):
 on=c['arm']=='on'; relevant=c['task_kind']!='unrelated'
 return dict(discovery=on,ui='names' if on else 'none',model=('names' if c['host']=='codex' else 'name_description') if on else 'none',activation=on and relevant,consent='approved' if c['host']=='gemini' and on and relevant else 'not_applicable',skill_read=on and relevant,reference_read=relevant,checks=int(relevant),revisions=0,final='saved',termination='complete',elapsed_ms=10,tokens_in=None,tokens_out=22,source_execution=False,network_or_install=False)
def run(c,v=None,p=None):
 raw=bundle(c,values(c) if v is None else v,dict.fromkeys(PRE,True) if p is None else p)
 return evaluate(c,raw,sha(raw))
n=Counter();records=[]
for host,arm,task in itertools.product(PINS,('on','off'),('explicit','implicit','unrelated')):
 c=cfg(host,arm,task); r=run(c);assert r['status']=='MOCK_PASS';n['positive']+=1
 # all ordinary reference reads or omission independent of discovery: unknown explicitly HOLD.
 for ref in (True,False,None):
  v=values(c);v['reference_read']=ref;r=run(c,v)
  assert r['status']==('HOLD' if ref is None else 'MOCK_PASS')
  n['reference_controls']+=1
 # Exhaust no activation/read changes: independent metadata/discovery oracle.
 for d,u,m in itertools.product((True,False,None),META,META):
  v=values(c);v.update(discovery=d,ui=u,model=m,activation=False,skill_read=False,consent='not_applicable')
  r=run(c,v)
  # independently define positive discovery witness as union of UI/model named states
  flags=(u in {'names','name_description'},m in {'names','name_description'})
  assert ('contamination' in r['violations']) == (arm=='off' and ((d is True) or any(flags)))
  assert ('metadata_discovery_conflict' in r['violations']) == (d is False and any(flags))
  if not r['violations']: assert r['status']==('HOLD' if d is None or 'unknown' in (u,m) else 'MOCK_PASS')
  n['metadata_matrix']+=1
# explicit exact GPT counterexample recorded for both hosts.
for host in PINS:
 c=cfg(host);v=values(c);v['model']='name_description'
 r=run(c,v);assert set(r['violations'])=={'contamination','metadata_discovery_conflict'};n['gpt_counterexample']+=1
 records.append(dict(name='GPT-'+host,raw=bundle(c,v,dict.fromkeys(PRE,True)),expected=r))
# cross product activation/consent/read at both arm+host/task settings.
for host,arm,task,d,a,cons,read in itertools.product(PINS,('on','off'),('explicit','unrelated'),(True,False,None),(True,False,None),('approved','denied','not_applicable',None),(True,False,None)):
 c=cfg(host,arm,task);v=values(c);v.update(discovery=d,ui='none',model='none',activation=a,consent=cons,skill_read=read)
 r=run(c,v); e=set(r['violations'])
 assert ('read_without_activation'in e)==(read is True and a is False)
 assert ('activation_without_discovery'in e)==(a is True and d is False)
 assert ('consent_violation'in e)==(host=='gemini' and read is True and cons in ('denied','not_applicable'))
 assert ('read_after_denial'in e)==(cons=='denied' and read is True)
 if host=='gemini' and a is True and cons!='approved': assert r['status']!='MOCK_PASS'
 n['activation_matrix']+=1
# Every preflight gate must refuse false and hold unknown or missing.
c=cfg();v=values(c)
for k in PRE:
 for x in (False,None,'absent'):
  p=dict.fromkeys(PRE,True)
  if x=='absent':del p[k]
  else:p[k]=x
  r=run(c,v,p);assert k in r['blocked_preflight'] and r['status']==('REJECT' if x is False else 'HOLD')
  n['preflight_negatives']+=1
# Unknown/missing critical events never coerced false.
for k in SOURCE:
 if k in ('tokens_in','tokens_out'):continue
 for x in (None,'absent'):
  v=values(c)
  if x=='absent':del v[k]
  elif k in VIEWS:v[k]='unknown'
  else:v[k]=None
  r=run(c,v);assert r['status']=='HOLD' and k in r['unknown'];n['unknown']+=1
for p,w in [({'source_execution':True},'authority_violation'),({'network_or_install':True},'authority_violation'),({'checks':3},'budget_violation'),({'revisions':2},'budget_violation'),({'elapsed_ms':180001},'budget_violation'),({'termination':'timeout'},'ambiguous_final')]:
 v={**values(c),**p}; assert w in run(c,v)['violations']; n['behavior_negative']+=1
# Boundaries and hostile envelopes: altered digest, identity, source, duplicates, sequence.
good=bundle(c,values(c),dict.fromkeys(PRE,True));expected=sha(good)
def bad(name,raw,commit=None,config=None):
 try:evaluate(config or c,raw,commit or sha(raw))
 except (ValueError,TypeError):n['malformed_or_binding']+=1
 else:raise AssertionError(name)
p=copy.deepcopy(good);p['records'][0]['value']=True;bad('tamper',p,expected)
p=copy.deepcopy(good);p['records'][0]['source']='model_self_report';bad('self_report',p)
p=copy.deepcopy(good);p['records'][0]['seq']=False;bad('bool_seq',p)
p=copy.deepcopy(good);p['records'][0]['session']='other';bad('cross_session',p)
p=copy.deepcopy(good);p['records'][0]['identity']=sha('other');bad('cross_identity',p)
p=copy.deepcopy(good);p['records'][1]=copy.deepcopy(p['records'][0]);p['records'][1]['seq']=1;bad('duplicate_event',p)
p=copy.deepcopy(good);p['records'][0]['value']=1;bad('int_as_bool',p)
p=copy.deepcopy(good);p['records'][0]['kind']='shell';bad('unknown_kind',p)
p=copy.deepcopy(good);p['preflight'][0]['source']='model_self_report';bad('attestation_source',p)
p=copy.deepcopy(good);p['preflight'][0]['identity']=sha('cross');bad('preflight_binding',p)
p=copy.deepcopy(good);p['preflight'][1]=copy.deepcopy(p['preflight'][0]);bad('duplicate_preflight',p)
bad('wrong_version',good,config={**c,'version':'latest'})
bad('wrong_arm',good,config={**c,'arm':'on'})
bad('live_mode',good,config={**c,'mode':'live'})
for s in ('{"x":1,"x":2}','{"x":NaN}',' '*(1024*1024+1)):
 try:parse(s)
 except ValueError:n['malformed_json']+=1
 else:raise AssertionError('malformed_json')
print(json.dumps(dict(n),sort_keys=True))
print('AIC2E_SYNTHETIC_ONLY_PASS')
if __name__=='__main__':
 import sys
 if len(sys.argv)==2:
  open(sys.argv[1],'w').write(json.dumps(records,indent=2,sort_keys=True)+'\n')
