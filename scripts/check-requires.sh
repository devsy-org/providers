#!/usr/bin/env bash
set -euo pipefail
provider="${1:?provider}"
version="${2:?version}"
manifest="${3:?provider.yaml}"
index="${4:-$(cd "$(dirname "$0")/.." && pwd)/providers.json}"
wanted="$(sed -n '/^requires:/,/^[^ ]/s/^  devsy:[[:space:]]*//p' "$manifest" | tr -d "\"'" | sed 's/[[:space:]]*$//')"
listed="$(jq -r --arg name "$provider" --arg version "$version" '
  def parts: ltrimstr("v") | split("-")[0] | split(".") | map(tonumber);
  [.providers[] | select(.name == $name) | (.requires // [])[]
    | select((.from | parts) <= ($version | parts))]
  | sort_by(.from | parts) | last | .devsy // ""' "$index")"
if [[ "$listed" == ">=0.0.0" ]]; then
    listed=""
fi
if [[ "$wanted" == "$listed" ]]; then
    exit 0
fi
echo "$provider ${version#v}: provider.yaml says requires.devsy is '${wanted}', providers.json says '${listed}'." >&2
echo "Add {\"from\": \"${version#v}\", \"devsy\": \"${wanted:->=0.0.0}\"} to the requires list of $provider in providers.json, merge that first, then release." >&2
exit 1
