#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD/.work/corpus
mkdir -p "$root/deps" "$root/out" "$root/mod"
export GOMODCACHE=$root/mod GOTOOLCHAIN=local GOPROXY=https://proxy.golang.org
env -u GOMODCACHE go build -o "$root/gospec" ./cmd/gospec
analyze() {
    local slug=$1 module=$2 version=$3 revision=$4 package=$5
    if [[ -n "${APP:-}" && "$slug" != "$APP" ]]; then return; fi
    go mod download -json "$module@$version" > "$root/$slug.json"
    local src
    src=$(python3 - "$root/$slug.json" "$revision" <<'PY'
import sys,json
data=json.load(open(sys.argv[1]))
assert data['Origin']['Hash']==sys.argv[2]
print(data['Dir'])
PY
)
    mkdir -p "$root/deps/$slug"
    install -m 0644 "$src/go.mod" "$root/deps/$slug/go.mod"
    if test -f "$src/go.sum"; then install -m 0644 "$src/go.sum" "$root/deps/$slug/go.sum"; fi
    (cd "$root/deps/$slug" && go mod download)
    bwrap --unshare-all --die-with-parent --new-session --clearenv \
        --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib /lib64 \
        --ro-bind "$src" /app --ro-bind "$root/mod" /mod --ro-bind "$root/gospec" /gospec \
        --proc /proc --dev /dev --tmpfs /tmp --chdir /app \
        --setenv PATH /usr/bin --setenv HOME /tmp --setenv GOMAXPROCS 2 \
        --setenv GOMODCACHE /mod --setenv GOPROXY off --setenv CGO_ENABLED 0 \
        /gospec generate -timeout 5m -packages "$package" -o - \
        > "$root/out/$slug.json" 2> "$root/out/$slug.log"
}
analyze v2 github.com/mccutchen/go-httpbin/v2 v2.26.0 8b1bc1433750404fefd2a419cda3720d3088701b ./httpbin
analyze whoami github.com/traefik/whoami v1.12.0 1ce75d01b6978863647da42557a707a479da3a51 .
analyze blackbox_exporter github.com/prometheus/blackbox_exporter v0.30.0 7e14eb2dbd65c994e7246622061ff61a33f942d2 .
analyze memos github.com/usememos/memos v0.31.0 2b2192d4e153bd04f1d325b60fd880cf00d68b01 ./server/frontend
if [[ -z "${APP:-}" ]]; then python3 scripts/check-corpus.py; fi
