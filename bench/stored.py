# Copyright 2025-2026 Andrew O'Shei
# SPDX-License-Identifier: Apache-2.0

"""Share of the number values an .ods file stores (office:value) that a tool's text gives, equal to 15 digits. No other tool is asked.

    python -I stored.py OUT/texts/ods SET/ods.list
"""
import sys,os,re,zipfile
from concurrent.futures import ProcessPoolExecutor
sys.path.insert(0,os.path.dirname(os.path.abspath(__file__)))
import score as sc
E=sys.argv[1].rstrip("/")+"/"; TOOLS=sorted(os.listdir(E))
VAL=re.compile(rb'office:value="([^"]+)"')
def one(p):
    try: s=zipfile.ZipFile(p).read("content.xml")
    except Exception: return None
    want=set()
    for v in set(VAL.findall(s)):
        try: x=abs(float(v))
        except ValueError: continue
        if x<1e300: want.add(x)
    if len(want)<5: return None
    n=os.path.basename(p)+".txt"
    return {t:1-len(sc.inexact(want,sc.numbers(E+t+"/"+n)))/len(want) for t in TOOLS}
if __name__=="__main__":
    ps=[l.strip() for l in open(sys.argv[2])]
    with ProcessPoolExecutor(6) as ex: r=[x for x in ex.map(one,ps) if x]
    for t in TOOLS: print("ods stored values",t,"files",len(r),"exact %.1f"%(100*sum(x[t] for x in r)/len(r)))
