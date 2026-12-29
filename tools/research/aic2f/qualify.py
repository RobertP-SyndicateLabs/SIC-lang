import itertools,json
from capture import *
def e(k,v,c=None):return k,v,c
def run(host,arm,events,want):
    data=mock_events(host,arm,events)
    result=evaluate(data,sha(data),host,arm)
    assert result['status']==want,(host,arm,events,want,result)
    if 'spans'in result:
        assert all(sha(data[s['offset']:s['offset']+s['length']])==s['digest'] for s in result['spans'])
    return data
counts={'metadata':0,'chronology':0,'binding':0}
for host,arm,inv,ui,model in itertools.product(PINS,('on','off'),(True,False,None),('none','names','name_description','unknown'),('none','names','name_description','unknown')):
    pos=ui in ('names','name_description') or model in ('names','name_description')
    bad=(arm=='off' and (pos or inv is True)) or (inv is False and pos)
    want='REJECT' if bad else 'HOLD' if inv is None or 'unknown'in (ui,model) else 'SYNTHETIC_PASS'
    run(host,arm,[e('inventory',inv),e('ui',ui),e('model',model)],want);counts['metadata']+=1
for host in PINS:
    start=[e('inventory',True),e('ui','names'),e('model','none')]
    request=e('activate_request',True,'r');consent=e('consent','approved','r');denied=e('consent','denied','r')
    result=e('activate_result',True,'r');read=e('skill_read',True,'r')
    for perm in itertools.permutations((request,consent,result,read)):
        run(host,'on',start+list(perm),'SYNTHETIC_PASS' if perm==(request,consent,result,read) else 'REJECT')
        counts['chronology']+=1
    for sequence,want in [([request],'HOLD'),([request,denied,result,read],'REJECT'),([request,denied,e('activate_result',False,'r')],'SYNTHETIC_PASS'),([request,consent,result,e('skill_read',True,'foreign')],'REJECT'),([request,result,read],'REJECT' if host=='gemini' else 'SYNTHETIC_PASS')]:
        run(host,'on',start+sequence,want);counts['chronology']+=1
    base=run(host,'off',[e('inventory',False),e('ui','none'),e('model','none'),e('reference_read',True)],'SYNTHETIC_PASS')
    for mutated in [base[:-1],base+b'{}\n',base.replace(b'"seq":0',b'"seq":1'),base.replace(b'"source":"host_inventory"',b'"source":"host_ui"'),base.replace(b'"seq":0',b'"seq":0,"seq":0')]:
        assert evaluate(mutated,sha(base),host,'off')['status']=='REJECT'
        assert evaluate(mutated,sha(mutated),host,'off')['status']=='REJECT'
        counts['binding']+=2
print(json.dumps({'counts':counts,'total':sum(counts.values()),'status':'SYNTHETIC_PASS','live':'HOLD'},sort_keys=True))
