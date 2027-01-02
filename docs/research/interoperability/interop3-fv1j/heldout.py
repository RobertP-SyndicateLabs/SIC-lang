"""Independent hand-authored root ABI and graph-shape follow-up, no ID admission."""
import json
from fixtures import HEAD,TAIL,work
def cases():
 yield (work('OracleLeaf',[],'BOOLEAN',['SIGIL active BE FALSE','BESTOW NOT active'])+
        work('Parent',[],'BOOLEAN',['SIGIL active BE TRUE','SUMMON WORK OracleLeaf TO YIELD SIGIL feedback','BESTOW active AND feedback']),[[]])
 yield (work('Parent',[('x','INTEGER')],'INTEGER',['SIGIL active BE x != 0','SUMMON WORK Leaf WITH SIGIL x, SIGIL active TO YIELD SIGIL result','BESTOW result'])+
        work('Leaf',[('x','INTEGER'),('toggle','BOOLEAN')],'INTEGER',['SIGIL active BE toggle','DISCERN active:','x BECOMES x + 2','OTHERWISE:','x BECOMES x - 2','CEASE DISCERN','BESTOW x']),[['0'],['-2'],['5']])
 yield (work('Leaf',[('a','BOOLEAN'),('b','BOOLEAN'),('x','INTEGER'),('d','INTEGER')],'BOOLEAN',['SIGIL active BE a OR (b AND (x / d > 0))','BESTOW active'])+
        work('Parent',[('x','INTEGER'),('a','BOOLEAN'),('d','INTEGER'),('b','BOOLEAN')],'BOOLEAN',['SIGIL active BE a AND b','SUMMON WORK Leaf WITH SIGIL a, SIGIL b, SIGIL x, SIGIL d TO YIELD SIGIL observedFlag','BESTOW active OR observedFlag']),[['2','true','0','false'],['2','false','0','true'],['-2','false','1','false'],['3','true','1','true']])
 yield (work('Parent',[('a','BOOLEAN'),('b','BOOLEAN')],'BOOLEAN',['SIGIL active BE a OR b','SIGIL count BE 2','REPEAT WHILE count > 0:','SUMMON WORK Flip WITH SIGIL active TO YIELD SIGIL flipped','active BECOMES flipped','count BECOMES count - 1','CEASE REPEAT','BESTOW active'])+
        work('Flip',[('flag','BOOLEAN')],'BOOLEAN',['SIGIL active BE NOT flag','BESTOW active']),[['true','false'],['false','false'],['false','true'],['true','true']])
if __name__=='__main__':
 for i,(body,inputs) in enumerate(cases()):print(json.dumps(dict(id=i,source=HEAD+body+TAIL,inputs=inputs,grid=[]),separators=(',',':')))
