#!/usr/bin/env bash
set -euo pipefail

state=$(mktemp -d)
trap 'rm -rf "$state"' EXIT
export state

# Simulate the dependency host without a network request or a real delay.
make() {
  [[ $# == 1 && $1 == bootstrap ]] || return 80
  echo attempt >> "$state/tries"
  if (( $(wc -l < "$state/tries") > failures )); then return 0; fi
  echo "$message"
  return 19
}
sleep() { echo "$1" >> "$state/waits"; }
export -f make sleep

check_bootstrap() {
  export message=$1 failures=$2
  local delays=$3 expected=$4 tries=$5 result=0
  : > "$state/tries"
  : > "$state/waits"
  bash .github/scripts/bootstrap.sh > "$state/result" || result=$?
  if [[ $(paste -sd, "$state/waits") != "$delays" || $result -ne $expected ||
        $(wc -l < "$state/tries") -ne $tries ]]; then
    cat "$state/result" >&2
    echo "Unexpected bootstrap result for $message" >&2
    exit 1
  fi
  if (( result != 0 )); then grep -q '^::error ' "$state/result"; fi
}

check_bootstrap 'go: immediate success' 0 '' 0 1
check_bootstrap 'curl: (22) The requested URL returned error: 429' 2 60,120 0 3
check_bootstrap 'npm error code E429' 3 60,120 19 3
check_bootstrap 'go: HTTP/2 429' 1 60 0 2
check_bootstrap 'npm error code E502' 2 15 19 2
check_bootstrap 'go: connection reset by peer' 1 15 0 2
check_bootstrap 'ValueError: digest mismatch for jar' 1 '' 19 1
check_bootstrap 'curl: (22) The requested URL returned error: 404' 1 '' 19 1
