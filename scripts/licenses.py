"""Collect versioned dependency notices and license fingerprints offline."""
import json
import os
import re
import subprocess
from hashlib import sha256
from pathlib import Path

root = Path(__file__).resolve().parents[1]
os.chdir(root)
go, npm = {}, {}
targets = [p for path in (Path("examples"), Path("integration"), Path("testdata"))
           for p in path.glob("**/go.mod") if not set(p.parts).intersection({"node_modules","vendor"})
           and all(not part.startswith("run-") for part in p.parts)]
targets.append(Path("go.mod"))
env = dict(os.environ, GOPROXY="off", GOWORK="off", GOTOOLCHAIN="local", GOMAXPROCS="2")


def classify(text):
    text = " ".join(text.lower().split())
    if "apache license" in text and "version 2.0" in text:
        return "Apache-2.0"
    if "permission is hereby granted" in text and "free of charge" in text:
        return "MIT"
    if "redistribution and use" in text and "binary form" in text:
        if "neither the name" in text or "may not be used to endorse" in text:
            return "BSD-3-Clause"
        return "BSD-2-Clause"
    if "mozilla public license" in text and "2.0" in text:
        return "MPL-2.0"
    if "permission to use, copy, modify" in text and "without fee" in text:
        return "ISC"
    if "unlicense" in text and "public domain" in text:
        return "Unlicense"
    return "REVIEW"


def notices(folder):
    files = sorted(f for f in folder.iterdir() if f.is_file()
                   and re.match(r"^(licen[cs]e|copying|notice)([._-].*)?$",f.name,re.I))
    if not files and (folder / "README.md").is_file():
        files = [folder / "README.md"]
    result = {}
    for path in files:
        data = path.read_bytes()
        result[path.name] = [classify(data.decode("utf-8","replace")),sha256(data).hexdigest()]
    return result


for path in sorted(targets):
    pattern = '{{with .Module}}{{if and .Version (not .Replace)}}{{.Path}}@{{.Version}}{{"\\t"}}{{.Dir}}{{end}}{{end}}'
    lines = subprocess.check_output(["go","list","-mod=readonly","-deps","-test","-f",pattern,"./..."],
                                     env=env,cwd=path.parent,text=True)
    for line in set(lines.splitlines()):
        if not line:
            continue
        name,folder=line.split("\t",1)
        if name not in go:
            if not folder:
                raise ValueError("missing module source for "+name)
            found=notices(Path(folder))
            go[name]={"notices":found,"uses":[]}
        go[name]["uses"].append(str(path.parent))

for path in sorted(Path("integration/sdk").glob("**/package-lock.json")):
    if "node_modules" in path.parts or any(part.startswith("run-") for part in path.parts):
        continue
    data=json.loads(path.read_text())
    for key,entry in data["packages"].items():
        if not key:
            continue
        package=entry.get("name",key.rsplit("node_modules/",1)[-1])+"@"+entry["version"]
        declared=entry.get("license")
        installed=path.parent/key/"package.json"
        if not declared and installed.is_file():
            meta = json.loads(installed.read_text())
            declared = meta.get("license")
            if not declared and meta.get("licenses"):
                declared = [item["type"] for item in meta["licenses"]]
            if not declared:
                declared = sorted({kind for kind,_ in notices(installed.parent).values() if kind != "REVIEW"})
        record=npm.setdefault(package,{"license":declared or "REVIEW","uses":[]})
        if str(path.parent) not in record["uses"]:
            record["uses"].append(str(path.parent))

review=[name for name,row in go.items() if not any(t!="REVIEW" for t,_ in row["notices"].values())]
review.extend(name for name,row in npm.items() if row["license"]=="REVIEW")
report={"scope":"Go build and test imports. npm lockfile inventory includes optional platform and regression dependencies. File signatures are heuristic. Review all license texts before distribution.",
        "goModules":len(targets),"goDependencies":len(go),"npmPackages":len(npm),
        "unclassified":sorted(review),"go":go,"npm":npm}
Path("reports").mkdir(exist_ok=True)
Path("reports/licenses.json").write_text(json.dumps(report,sort_keys=True,indent=1)+"\n")
print("Go modules",len(targets),"Go dependencies",len(go),"npm dependencies",len(npm),"unclassified",len(review))
