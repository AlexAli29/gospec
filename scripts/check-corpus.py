"""Check only the manually sampled operations and known diagnostic boundaries."""
import json
from pathlib import Path

root = Path(".work/corpus/out")
expected = {
    "v2": {
        "GET /", "GET /encoding/utf8", "GET /forms/post", "GET /get",
        "GET /websocket/echo", "HEAD /head", "DELETE /delete", "PATCH /patch",
        "POST /post", "PUT /put", "POST /upload", "PUT /upload", "PATCH /upload",
    },
    "memos": {"GET /robots.txt", "GET /sitemap.xml"},
}

for slug, operations in expected.items():
    doc = json.loads((root / (slug + ".json")).read_text())
    actual = {method.upper() + " " + path for path, methods in doc["paths"].items()
              for method in methods}
    if actual != operations:
        raise ValueError((slug, operations - actual, actual - operations))
    if slug == "memos":
        schemas = doc["components"]["schemas"]
        sitemap = schemas["sitemapURLSetXML"]
        if sitemap["xml"]["name"] != "urlset" or not sitemap["properties"]["xmlns"]["xml"]["attribute"]:
            raise ValueError("missing XML element or attribute mapping")
        if "loc" not in schemas["sitemapURLXML"]["properties"]:
            raise ValueError("missing child XML element")
    print(slug, len(actual), "sampled operations matched")

for slug in ("whoami", "blackbox_exporter"):
    log = (root / (slug + ".log")).read_text()
    if "EMPTY" not in log or log.count("DYNAMIC_ROUTE") != 8:
        raise ValueError("review changed coverage for " + slug)
    print(slug, "UNSUPPORTED method-independent registrations")
