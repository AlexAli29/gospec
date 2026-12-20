"""Validate local Pages links, the search index, the evidence and the video timeline."""
import json
import re
import xml.etree.ElementTree as ET
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import urljoin, urlparse, unquote

root = Path(__file__).resolve().parents[1]
origin = "https://alexali29.github.io/gospec/"
base = urlparse(origin).path
anchors = {}
links = []


class Document(HTMLParser):
    def __init__(self, source):
        super().__init__()
        self.source = source
        self.ids = set()

    def handle_starttag(self, tag, values):
        attrs = dict(values)
        if "id" in attrs:
            value = attrs["id"]
            assert value not in self.ids, (self.source, "duplicate id", value)
            self.ids.add(value)
        for key in ("src", "href", "poster"):
            if key in attrs:
                links.append((self.source, attrs[key]))


def read_json(name):
    return json.loads((root / name).read_text(encoding="utf-8"))


files = [root / "index.html", root / "404.html"]
for folder in ["docs", "examples", "compatibility", "watch", "swagger"]:
    files.extend((root / folder).rglob("*.html"))
for page in files:
    source = page.relative_to(root).as_posix()
    doc = Document(source)
    doc.feed(page.read_text(encoding="utf-8"))
    doc.close()
    anchors[page] = doc.ids

index = read_json("assets/index.json")
links.extend(("index.html", item["url"]) for item in index)
css = (root / "assets/site.css").read_text(encoding="utf-8")
links.extend(("assets/site.css", path.strip("'\"")) for path in re.findall(r"url\((.*?)\)", css))
urls = [entry.text for entry in ET.parse(root / "sitemap.xml").iterfind(".//{*}loc")]
links.extend(("sitemap.xml", url) for url in urls)
assert len(set(urls)) == len(urls) == len(files) - 2
for source, target in links:
    absolute = urljoin(origin + source, target)
    parsed = urlparse(absolute)
    if parsed.hostname != urlparse(origin).hostname:
        assert absolute.startswith(("https://github.com/AlexAli29/gospec", "http://127.0.0.1:8080/")), absolute
        continue
    assert parsed.path.startswith(base), (source, target)
    path = root / unquote(parsed.path[len(base):])
    if path.is_dir():
        path /= "index.html"
    assert path.is_file() and path.resolve().is_relative_to(root), (source, target)
    if parsed.fragment:
        assert unquote(parsed.fragment) in anchors[path], (source, target)

matrix = read_json("compatibility/matrix.json")
registry = read_json("compatibility/server-versions.json")
assert registry["tree"] == matrix["Tree"]
results = matrix["Results"]
servers = registry["servers"]
profiles = {row["Profile"] for row in results}
assert len(servers) == 44 and len(profiles) == 22 and len(results) == 968
assert {(row["Adapter"], row["Profile"]) for row in results if row["Status"] == "PASS"} == {
    (server, profile) for server in servers for profile in profiles
}

for row in results:
    server = servers[row["Adapter"]]
    assert server["module"] == row["Framework"] and server["registry"] == row["Version"]
    if row["Adapter"] == "gin":
        log = (root / "compatibility" / row["Log"]).read_text(encoding="utf-8")
        assert log.rstrip().endswith("PASS " + row["ID"]), row["ID"]

timeline = read_json("_source/timing.json")
assert timeline[0]["start"] == 0 and timeline[-1]["start"] + timeline[-1]["seconds"] == 95
for name, count in (("chapters", 1), ("overview-en", 2), ("overview-ru", 2)):
    track = (root / f"assets/{name}.vtt").read_text(encoding="utf-8").strip()
    header, *cues = track.split("\n\n")
    assert header == "WEBVTT" and len(cues) == count * len(timeline)
    last = "00:00:00.000"
    for i, cue in enumerate(cues):
        times, text = cue.split("\n", 1)
        begin, end = times.split(" --> ")
        assert last <= begin < end <= "00:01:35.000" and text.strip(), cue
        if name == "chapters":
            assert text == timeline[i]["title"]
        last = end
print(f"Checked {len(files)} HTML files, {len(links)} references, {len(index)} search entries, "
      f"{len(results)} test results and {len(timeline)} chapters.")
