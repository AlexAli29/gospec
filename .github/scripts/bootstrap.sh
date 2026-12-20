#!/usr/bin/env bash
set -euo pipefail

log=$(mktemp)
trap 'rm -f "$log"' EXIT

# Limit retries to transient download errors during dependency installation.
transient='ECONNRESET|ETIMEDOUT|EAI_AGAIN|connection reset by peer|i/o timeout|TLS handshake timeout|temporary failure in name resolution|curl: \((6|7|18|28|52|56)\)'
transient+='|(: |HTTP/[0-9.]+ |npm (error|ERR!) (code E)?)(429|50[0234])([ :]|$)'
for attempt in 1 2; do
  if make bootstrap 2>&1 | tee "$log"; then
    exit 0
  else
    status=$?
  fi
  if (( attempt == 1 )) && grep -Eiq "$transient" "$log"; then
    echo '::warning::A dependency download failed. Retrying bootstrap once in 15 seconds.'
    sleep 15
    continue
  fi

  # Keep full logs in Actions. Only annotate bounded error lines and omit URLs.
  awk '
    /^(npm (error|ERR!)|go: |curl: |fatal: |ValueError: |make: \*\*\*)/ && count++ < 6 {
      line = $0
      gsub(/https?:\/\/[^[:space:]]+/, "[URL]", line)
      gsub(/\r/, "", line)
      gsub(/%/, "%25", line)
      print "::error title=Dependency installation::" substr(line, 1, 400)
    }' "$log"
  exit "$status"
done
