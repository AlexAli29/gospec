# External source review

Linux amd64. The a2ceeab CLI was built with Go 1.27.5. Offline analysis used the system Go 1.27.4 toolchain inside separate bubblewrap namespaces. Each application tree and its dependency cache were mounted read-only. No application executable was run. Reproduce with `bash scripts/corpus.sh` after installing the dependencies described in [testing](../docs/testing.md). Set APP to a row ID to repeat one.

|ID|Upstream revision|License|Manually reviewed slice|Result|
|---|---|---|---|---|
|v2|[go-httpbin v2.26.0](https://github.com/mccutchen/go-httpbin/blob/8b1bc1433750404fefd2a419cda3720d3088701b/httpbin/httpbin.go#L165-L225)|MIT|13 explicitly method-qualified ServeMux registrations|13 matching method/path pairs after correcting the exact-root pattern. 51 additional dynamic route diagnostics.|
|whoami|[Traefik whoami v1.12.0](https://github.com/traefik/whoami/blob/1ce75d01b6978863647da42557a707a479da3a51/app.go#L80-L91)|Apache-2.0|8 method-independent mux registrations including a gRPC handler|0 inferred operations, 8 DYNAMIC_ROUTE diagnostics and EMPTY.|
|blackbox_exporter|[Prometheus blackbox exporter v0.30.0](https://github.com/prometheus/blackbox_exporter/blob/7e14eb2dbd65c994e7246622061ff61a33f942d2/main.go#L186-L290)|Apache-2.0|Runtime prefix including /probe, /config, /logs and /-/healthy|0 inferred operations, 8 DYNAMIC_ROUTE diagnostics and EMPTY.|
|memos|[Memos v0.31.0](https://github.com/usememos/memos/blob/2b2192d4e153bd04f1d325b60fd880cf00d68b01/server/frontend/frontend.go#L124-L208)|MIT|Two Echo routes in server/frontend|GET /robots.txt and GET /sitemap.xml found. The sitemap exposed a defect in XML field naming and attribute mapping.|

These results concern static route recovery. They do not establish runtime, response, authorization or generated SDK compatibility. The corpus includes different server designs, with three applications using net/http and one using Echo. The method-independent handlers still require explicit mapping.
