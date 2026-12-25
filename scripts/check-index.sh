#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
expected="$(for f in */go.mod; do echo "${f%/go.mod}"; done | LC_ALL=C sort)"
jq -e '.schemaVersion == 1 and all(.providers[]; .source == "devsy-org/devsy-provider-" + .name)' providers.json >/dev/null
diff <(echo "$expected") <(jq -r '.providers[].name' providers.json)
jq -e 'all(.providers[];
  ((.requires // []) | all(.[]; (.from | test("^[0-9]+\\.[0-9]+\\.[0-9]+$")) and (.devsy | type == "string" and length > 0)))
  and ((.status // "active") | IN("active", "deprecated", "retired"))
  and ((.replacedBy // null) as $next | $next == null or $next != .name))' providers.json >/dev/null
jq -e '[.providers[].name] as $names | all(.providers[]; .replacedBy == null or (.replacedBy | IN($names[])))' providers.json >/dev/null
