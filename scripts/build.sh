#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
set -euo pipefail

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"
output_dir="${NACHT_DIST:-dist}"
target="${1:-all}"
case "$target" in
    all|windows|linux) ;;
    *) printf 'Usage: %s [all|windows|linux]\n' "$0" >&2; exit 2 ;;
esac
if [[ -n "${VERSION:-}" && ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$ ]]; then
    printf 'Invalid VERSION: %s\n' "$VERSION" >&2
    exit 2
fi

mkdir -p -- "$output_dir"
output_dir="$(cd -- "$output_dir" && pwd)"
for os in windows linux; do
    if [[ "$target" != all && "$target" != "$os" ]]; then continue; fi
    suffix=""
    version="${VERSION:-0.1.1}"
    mod=readonly
    link_flags="-X main.version=$version"
    if [[ "$os" == windows ]]; then
        suffix=".exe"
        mod=vendor
        link_flags="-X main.version=${VERSION:-0.4.0} -buildid="
    fi
    binary="$output_dir/nacht-${os}-amd64${suffix}"
    GOOS="$os" GOARCH=amd64 CGO_ENABLED=0 "${GO:-go}" build \
      -trimpath -buildvcs=false -mod="$mod" -ldflags "$link_flags" -o "$binary" ./cmd/nacht
    printf '%s\n' "$binary"
done
