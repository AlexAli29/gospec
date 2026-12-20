"""Regenerate SDKs after an actual Go package move, then break an existing DTO."""
import hashlib
from concurrent.futures import ThreadPoolExecutor
from threading import Lock
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

root=Path(__file__).resolve().parents[1]
os.chdir(root)
keys=subprocess.check_output(["go","run","./cmd/matrix"],text=True)
profiles=[key.split("/",1)[1] for key in keys.splitlines() if key.startswith("gin/")]
assert len(profiles)==len(set(profiles))==22,profiles
resume="--resume" in sys.argv
if resume:sys.argv.remove("--resume")
if sys.argv[1:]:
    if not set(sys.argv[1:])<=set(profiles):
        raise ValueError("unknown profile")
    profiles=sys.argv[1:]
    report=Path(".work/evolution-subset.json")
else:
    report=Path("reports/evolution.json")
report.parent.mkdir(parents=True,exist_ok=True)
records={}
lock=Lock()
out=Path(".work/evolution-logs")
out.mkdir(exist_ok=True)
with TemporaryDirectory(dir=root/".work") as folder:
    work=Path(folder)
    for src in list(root.glob("*.go"))+[root/"go.mod",root/"go.sum"]:
        shutil.copy2(src,work/src.name)
    for part in ["cmd","internal","observe","swaggerui","integration/gin","integration/sdk"]:
        shutil.copytree(part,work/part,ignore=shutil.ignore_patterns("node_modules","run-*"))
    digest=hashlib.sha256()
    for file in sorted(work.rglob("*")):
        if file.is_file():
            digest.update(str(file.relative_to(work)).encode()+b"\0"+hashlib.sha256(file.read_bytes()).digest())
    for cmd in [["go","version"],["node","--version"]]:
        digest.update(subprocess.check_output(cmd))
    digest.update(Path(__file__).read_bytes())
    digest.update(repr(profiles).encode())
    identity=digest.hexdigest()
    if resume and report.exists():
        prior=json.loads(report.read_text())
        if identity!=prior["tree"]:raise ValueError("input fingerprint changed")
        records=prior["results"]
    (work/".work").mkdir()
    (work/".work/clients").symlink_to(root/".work/clients",target_is_directory=True)
    for module in ["integration/sdk","integration/sdk/rtk","integration/sdk/angular"]:
        (work/module/"node_modules").symlink_to(root/module/"node_modules",target_is_directory=True)
    original=Path("integration/gin/main.go").read_text()
    model_text=original[original.index("type Create "):original.index("func trace(")]
    blocks=re.findall(r"(?ms)^type (\w+) struct \{.*?^\}",model_text)
    assert set(blocks)=={"Item","Create","Page","Problem","Patch"}
    moved=original.replace(model_text,"\n".join(f"type {name} = contracts.{name}" for name in blocks)+"\n")
    moved=moved.replace("import (",'import (\n "example.org/ginapi/internal/contracts"')
    types="package contracts\n\ntype Unrelated struct{ Name bool }\n"+"\n".join(
        reversed(re.findall(r"(?ms)^type \w+ struct \{.*?^\}",model_text)))+"\n"
    path=work/"integration/gin/internal/contracts"
    path.mkdir(parents=True)
    module=work/"integration/gin"
    for stage in ["baseline","moved","broken"]:
        if stage!="baseline":
            (module/"main.go").write_text(moved)
            (path/"moved.go").write_text(types if stage=="moved" else types.replace('json:"id"','json:"identifier"'))
        raw=subprocess.check_output(["go","run","./cmd/gospec","generate","-strict","-dir","integration/gin","-o","-"],cwd=work)
        if stage=="baseline":
            reference=raw
        elif stage=="moved":
            if raw!=reference:raise ValueError("wire contract changed during package move")
        elif raw==reference:raise ValueError("breaking control did not change the document")
        print(stage,hashlib.sha256(raw).hexdigest(),flush=True)
        def execute(profile):
            if stage!="baseline" and records[profile].get("baseline")!="PASS":return
            artifact=out/(profile+"-"+stage+".json")
            log=out/(profile+"-"+stage+".log")
            result=records.setdefault(profile,{})
            if resume and result.get(stage)=="PASS" and log.exists():
                if hashlib.sha256(log.read_bytes()).hexdigest()==result["logs"][stage]:
                    print(profile,stage,"REUSE",flush=True)
                    return
            env=dict(os.environ,GOSPEC_SURFACE=str(artifact.resolve()),GOPROXY="off",GOMAXPROCS="2",
                     GOSPEC_BREAKING_CONTROL="1" if stage=="broken" else "0")
            cmd=["node","integration/sdk/test.mjs","gin",profile]
            with log.open("w") as stream:
                proc=subprocess.run(cmd,cwd=work,env=env,stdout=stream,stderr=subprocess.STDOUT,timeout=300)
            text=log.read_text()
            passed=False
            if stage=="broken":
                evidence=re.search(r"error TS(?:2339|2551|2353|2322|2741).*\b(?:id|identifier|Item)\b|missing Item\.id\b",text)
                passed=proc.returncode!=0 and evidence is not None
                if evidence:result["detected"]=evidence.group()[:250]
            elif proc.returncode==0 and text.rstrip().endswith("PASS gin/"+profile):
                surface=json.loads(artifact.read_text())
                digest=hashlib.sha256(json.dumps(surface,sort_keys=True).encode()).hexdigest()
                if stage=="baseline":
                    result.update(surface=digest,files=sorted(surface))
                passed=bool(surface) and result["surface"]==digest
            result.setdefault("logs",{})[stage]=hashlib.sha256(log.read_bytes()).hexdigest()
            result[stage]="PASS" if passed else "FAIL"
            print(profile,stage,result[stage],flush=True)
            with lock:
                temp=report.with_suffix(".tmp")
                temp.write_text(json.dumps({"tree":identity,"results":records},indent=2,sort_keys=True)+"\n")
                temp.replace(report)
        with ThreadPoolExecutor(2) as pool:
            list(pool.map(execute,profiles))
if any(row.get(stage)!="PASS" for stage in ["baseline","moved","broken"] for row in records.values()):
    raise SystemExit(1)
