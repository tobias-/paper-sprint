#!/usr/bin/env bash
set -euo pipefail

name=$1
version=$2
revision=$3
if [[ ! $name =~ ^[[:alnum:]][[:alnum:]_.-]*$ ||
      ! $version =~ ^(dev|v[0-9]+\.[0-9]+\.[0-9]+)$ ||
      ! $revision =~ ^[a-f0-9]{7}$ ]]; then
    echo "Expected a binary name, dev or vMAJOR.MINOR.PATCH, and a seven-character Git revision" >&2
    exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/dist"
for os in linux darwin windows; do
    for arch in amd64 arm64; do
        binary=$name
        if [[ $os == windows ]]; then binary+=.exe; fi
        archive="$work/dist/${name}_${version}_${os}_${arch}"
        echo "Building $os/$arch"
        CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
            -ldflags "-X github.com/tobias-/paper-sprint/internal/cli.version=$version -X github.com/tobias-/paper-sprint/internal/cli.revision=$revision" \
            -o "$work/$binary" ./cmd/paper-sprint
        if [[ $os == windows ]]; then
            zip -qj "$archive.zip" "$work/$binary"
            unzip -tq "$archive.zip"
        else
            tar -czf "$archive.tar.gz" -C "$work" "$binary"
            tar -tzf "$archive.tar.gz" >/dev/null
        fi
    done
done
(
    cd "$work/dist"
    sha256sum ./*.tar.gz ./*.zip > SHA256SUMS
    sha256sum -c SHA256SUMS
)
rm -rf dist
mv "$work/dist" dist
