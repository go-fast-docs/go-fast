# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Words with one yardstick for every tool, in which go-fast has no vote and the other tools keep their own:
what at least two engines other than go-fast give. It favours the others: each helps to set what it is judged by.


    python -I novote.py OUT/texts FORMAT,...

Only formats with three such engines; with two, each would score 100 by definition. Same files for every tool."""
import sys,os,collections
from concurrent.futures import ProcessPoolExecutor
sys.path.insert(0,os.path.dirname(os.path.abspath(__file__)))
import score as sc
T=sys.argv[1].rstrip("/")+"/"
def one(a):
    f,tools,n=a
    got={t:sc.words(f"{T}{f}/{t}/{n}") for t in tools}
    w=[x for x in sc.agreed(sc.witnesses(f,"go-fast",got)) if not x.isdigit()]
    num={t:sc.numbers(f"{T}{f}/{t}/{n}") for t in tools}
    by={}
    for t in tools:
        e=sc.engine(f,t)
        if e!="go-fast": by.setdefault(e,set()).update(v for v,_ in num[t])
    d=[v for v,c in collections.Counter(v for s in by.values() for v in s).items() if c>1]
    return {t:(sum(x in got[t] for x in w)/len(w) if len(w)>=20 else None, 1-len(sc.inexact(d,num[t]))/len(d) if len(d)>=5 else None) for t in tools}
if __name__=="__main__":
    for f in sys.argv[2].split(","):
        tools=sorted(os.listdir(T+f))
        if len({sc.engine(f,t) for t in tools}-{"go-fast"})<3: print(f,"fewer than three engines"); continue
        names=sorted({n for t in tools for n in os.listdir(f"{T}{f}/{t}")})
        with ProcessPoolExecutor(6) as ex: r=list(ex.map(one,[(f,tools,n) for n in names],chunksize=8))
        def m(t,i):
            v=[x[t][i] for x in r if x[t][i] is not None]; return 100*sum(v)/len(v),len(v)
        for t in sorted(tools,key=lambda t:-m(t,0)[0]): print(f"{f:5} {t:13} files {m(t,0)[1]:4} words {m(t,0)[0]:5.1f} exact {m(t,1)[0]:5.1f}")
