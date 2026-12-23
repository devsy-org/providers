#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
expected="$(for f in */go.mod; do echo "${f%/go.mod}"; done | LC_ALL=C sort)"
jq -e '.schemaVersion == 1 and all(.providers[]; .source == "devsy-org/devsy-provider-" + .name)' providers.json >/dev/null
diff <(echo "$expected") <(jq -r '.providers[].name' providers.json)
