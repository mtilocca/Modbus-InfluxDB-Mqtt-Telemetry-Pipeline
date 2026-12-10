#!/usr/bin/env bash
# Build both .deb packages for one architecture.
#   scripts/build-deb.sh <version> <goarch> [goarm]   e.g. 0.1.0 arm64 | 0.1.0 arm 7
# Needs nfpm (go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest). Output: out/*.deb
set -euo pipefail
VERSION="${1:?version}"; GOARCH="${2:?goarch}"; GOARM="${3:-}"
VERSION="${VERSION#v}"
case "$GOARCH$GOARM" in
  amd64) NFPM_ARCH=amd64; SUFFIX=amd64 ;;
  arm64) NFPM_ARCH=arm64; SUFFIX=arm64 ;;
  arm7)  NFPM_ARCH=arm7;  SUFFIX=armv7 ;;
  *) echo "unsupported: $GOARCH $GOARM" >&2; exit 1 ;;
esac
cd "$(dirname "$0")/.."
mkdir -p out
for app in modbusmqtt rtuserver; do
  BIN="out/$app-linux-$SUFFIX"
  [ -f "$BIN" ] || (cd go && CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOARM="$GOARM" \
      go build -trimpath -ldflags="-s -w" -o "../$BIN" "./src/$app")
  VERSION="$VERSION" NFPM_ARCH="$NFPM_ARCH" BIN="$BIN" \
    nfpm package --config "packaging/nfpm/$app.yaml" --packager deb --target out/
done
ls -l out/*.deb
