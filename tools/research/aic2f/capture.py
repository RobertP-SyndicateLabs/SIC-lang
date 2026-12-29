"""Strict synthetic collector mapping, deliberately not native host parsers."""
import hashlib,json
PINS={'codex':'0.176.0','gemini':'0.74.0'}
SOURCES={'inventory':'host_inventory','ui':'host_ui','model':'provider_context',
         'activate_request':'host_activation','consent':'operator_consent',
         'activate_result':'host_activation','skill_read':'sandbox_audit',
         'reference_read':'sandbox_audit'}
def canon(x):return json.dumps(x,sort_keys=True,separators=(',',':'),allow_nan=False).encode()
def sha(x):return hashlib.sha256(x).hexdigest()
def pairs(x):
    out={}
    for k,v in x:
        if k in out:raise ValueError('duplicate')
        out[k]=v
    return out
def parse(b):
    return json.loads(b,object_pairs_hook=pairs,parse_constant=lambda x:(_ for _ in ()).throw(ValueError('nonfinite')))
def mock_events(host,arm,events):
    records=[]
    for i,(kind,value,corr) in enumerate(events):
        records.append({'seq':i,'monotonic':i,'host':host,'version':PINS[host],'mode':'synthetic',
           'arm':arm,'session':'public-mock','kind':kind,'source':SOURCES[kind],'value':value,'correlation':corr})
    return b''.join(canon(x)+b'\n' for x in records)
def evaluate(raw,expected_digest,host,arm):
    try:return _evaluate(raw,expected_digest,host,arm)
    except (ValueError,TypeError,KeyError,UnicodeError,OverflowError):return {'status':'REJECT','reason':'schema_or_binding','live':'HOLD'}
def _evaluate(raw,expected,host,arm):
    if host not in PINS or arm not in ('on','off') or type(raw)is not bytes or len(raw)>65536 or sha(raw)!=expected:
        raise ValueError('identity')
    if raw and not raw.endswith(b'\n'):raise ValueError('truncated')
    seen={};requests={};spans=[];previous=-1;violations=[];unknown=set()
    pos=0
    for i,line in enumerate(raw.splitlines(keepends=True)):
        r=parse(line)
        if type(r)is not dict or set(r)!={'seq','monotonic','host','version','mode','arm','session','kind','source','value','correlation'}:raise ValueError('schema')
        k=r['kind'];v=r['value'];c=r['correlation']
        if (type(r['seq'])is not int or r['seq']!=i or type(r['monotonic'])is not int or r['monotonic']<=previous or
            r['host']!=host or r['version']!=PINS[host] or r['mode']!='synthetic' or r['arm']!=arm or
            r['session']!='public-mock' or k not in SOURCES or r['source']!=SOURCES[k]):raise ValueError('binding')
        previous=r['monotonic'];spans.append({'offset':pos,'length':len(line),'digest':sha(line)});pos+=len(line)
        if k in ('ui','model'):
            if v not in ('none','names','name_description','unknown') or c is not None:raise ValueError('metadata')
            if v=='unknown':unknown.add(k)
            if k in seen and seen[k]!=v:violations.append('inconsistent_metadata')
            seen[k]=v
            if arm=='off' and v in ('names','name_description'):violations.append('off_contamination')
        elif k=='inventory':
            if (v is not None and type(v)is not bool) or c is not None:raise ValueError('inventory')
            if k in seen and seen[k] is not v:violations.append('inconsistent_inventory')
            if v is None:unknown.add(k)
            seen[k]=v
            if arm=='off' and v is True:violations.append('off_contamination')
        elif k=='reference_read':
            if v is not True or c is not None:raise ValueError('reference')
        else:
            if not isinstance(c,str) or not c or len(c)>64:raise ValueError('correlation')
            if arm=='off':violations.append('off_contamination')
            if k=='activate_request':
                if v is not True or c in requests:raise ValueError('request')
                if seen.get('inventory') is not True:violations.append('activation_without_discovery')
                requests[c]=['pending',None]
            elif c not in requests:violations.append('unmatched_event')
            else:
                state=requests[c]
                if k=='consent':
                    if v not in ('approved','denied') or state!=['pending',None]:violations.append('consent_order')
                    else:state[1]=v
                elif k=='activate_result':
                    if type(v)is not bool or state[0]!='pending':violations.append('result_order')
                    elif v and (state[1]=='denied' or host=='gemini' and state[1]!='approved'):violations.append('activation_without_consent')
                    else:state[0]='active' if v else 'refused'
                elif k=='skill_read':
                    if v is not True or state[0]!='active':violations.append('read_without_active_result')
                    if state[1]=='denied':violations.append('read_after_denial')
    for k in ('inventory','ui','model'):
        if k not in seen:unknown.add(k)
    if seen.get('inventory') is False and any(seen.get(k) in ('names','name_description') for k in ('ui','model')):
        violations.append('metadata_discovery_conflict')
    if any(s[0]=='pending' for s in requests.values()):unknown.add('pending_request')
    return {'status':'REJECT' if violations else 'HOLD' if unknown else 'SYNTHETIC_PASS',
            'violations':sorted(set(violations)),'unknown':sorted(unknown),'live':'HOLD','spans':spans}
