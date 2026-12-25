#!/usr/bin/env bash
set -euo pipefail
provider="${1:?provider}"
version="${2:?version}"
root="$(cd "$(dirname "$0")/.." && pwd)"
repo="devsy-org/devsy-provider-$provider"
tag="v${version#v}"
cd "$root/$provider"
GORELEASER_CURRENT_TAG="$tag" goreleaser release --clean --skip=publish,announce,validate
go run ./hack/provider/main.go "$tag" >dist/provider.yaml
"$root/scripts/check-requires.sh" "$provider" "$tag" dist/provider.yaml
mapfile -t assets < <(jq -r '.[] | select(.type == "Uploadable Binary" or .type == "Binary" and .extra.ID == "default") | .path' dist/artifacts.json | sort -u)
test "${#assets[@]}" -gt 0
(cd dist && test -s provider.yaml && test -s checksums.txt)
if [[ -f "$provider.svg" ]]; then
    assets+=("$provider.svg")
fi
if [[ "${DRY_RUN:-}" == "true" ]]; then
    printf '%s\n' "${assets[@]}" dist/checksums.txt dist/provider.yaml
    exit 0
fi
if ! gh release view "$tag" --repo "$repo" >/dev/null 2>&1; then
    gh release create "$tag" --repo "$repo" --draft --title "$tag" \
        --notes "Built from https://github.com/devsy-org/providers/releases/tag/$provider-$tag"
fi
gh release upload "$tag" "${assets[@]}" dist/checksums.txt dist/provider.yaml --repo "$repo" --clobber
gh release edit "$tag" --repo "$repo" --draft=false --latest
