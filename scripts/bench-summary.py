"""Summarize repeated measurements without conflating the three cache states."""
import json
import statistics as stats
import sys
from pathlib import Path

files=[Path(p) for p in sys.argv[1:]]
if len(files)<5:
    raise SystemExit("Pass at least five JSON outputs of go run ./cmd/scale")
runs=[json.loads(path.read_text()) for path in files]
host={k:v for k,v in runs[0].items() if k!="results"}
if not all({k:v for k,v in run.items() if k!="results"}==host for run in runs):
    raise ValueError("different measurement environments")
keys=[(size,stage)for size in (100,1000,10000) for stage in ("cold","warm","edit")]
for run in runs:
    if [(r["Size"],r["Run"]) for r in run["results"]]!=keys:
        raise ValueError("missing or reordered measurement")
summary=[]
for key,rows in zip(keys,zip(*(run["results"] for run in runs))):
    size,stage=key
    elapsed=[r["ElapsedMS"] for r in rows]
    median=stats.median(elapsed)
    mad=stats.median(abs(v-median) for v in elapsed)
    max_ms={100:5000,1000:12000,10000:60000}[size]
    max_rss={100:1,1000:2,10000:4}[size]*1024**2
    if len({r["OutputBytes"] for r in rows})!=1 or any(r["Hits"]!=int(stage=="warm") for r in rows):
        raise ValueError("inconsistent output size or cache observations")
    peak=max(r["PeakRSSKiB"] for r in rows)
    if max(elapsed)>max_ms or peak>max_rss:
        raise ValueError("budget regression")
    summary.append(dict(size=size,stage=stage,medianMs=median,madMs=mad,minMs=min(elapsed),
                   maxMs=max(elapsed),peakKiB=peak,budgetMs=max_ms,budgetKiB=max_rss,
                   allocations=stats.median(r["Mallocs"] for r in rows),
                   bytesAllocated=stats.median(r["AllocBytes"] for r in rows),
                   visitedNodes=stats.median(r["Nodes"] for r in rows),
                   outputBytes=rows[0]["OutputBytes"]))
out={"host":host,"summary":summary,"runs":[r["results"] for r in runs]}
Path("reports").mkdir(exist_ok=True)
Path("reports/bench-samples.json").write_text(json.dumps(out,indent=2)+"\n")
