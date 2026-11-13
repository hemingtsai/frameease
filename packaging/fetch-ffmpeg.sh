#!/usr/bin/env bash
# Download the Windows build of FFmpeg pinned in ffmpeg.lock.json, verify its
# SHA-256 and unpack the programs and libraries the application needs.
#
# The result lives in packaging/ffmpeg/bin and is never committed.
set -euo pipefail

cd "$(dirname "$0")/.."

LOCK="packaging/ffmpeg.lock.json"
OUT="packaging/ffmpeg"

read_lock() {
	python3 - "$LOCK" "$1" <<'PY'
import json, sys
print(json.load(open(sys.argv[1]))[sys.argv[2]])
PY
}

URL="$(read_lock url)"
SHA="$(read_lock sha256)"
VERSION="$(read_lock version)"

if [ -x "$OUT/bin/ffmpeg.exe" ] && [ -x "$OUT/bin/ffprobe.exe" ]; then
	echo "ffmpeg ${VERSION} already unpacked in ${OUT}/bin"
	exit 0
fi

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

echo "downloading ${URL}"
curl -fSL --retry 3 --retry-delay 2 -o "$TMP/ffmpeg.zip" "$URL"

echo "verifying SHA-256"
if command -v sha256sum >/dev/null 2>&1; then
	echo "${SHA}  ${TMP}/ffmpeg.zip" | sha256sum -c -
else
	echo "${SHA}  ${TMP}/ffmpeg.zip" | shasum -a 256 -c -
fi

echo "unpacking"
unzip -q "$TMP/ffmpeg.zip" -d "$TMP/extract"
BIN_DIR="$(find "$TMP/extract" -type d -name bin | head -n 1)"
if [ -z "$BIN_DIR" ]; then
	echo "the archive has no bin directory" >&2
	exit 1
fi

rm -rf "$OUT"
mkdir -p "$OUT/bin"
cp "$BIN_DIR"/*.exe "$BIN_DIR"/*.dll "$OUT/bin/" 2>/dev/null || true
rm -f "$OUT/bin/ffplay.exe"

# Keep the exact set of files for the release notes and the licence scan.
( cd "$OUT/bin" && shasum -a 256 ./* > SHA256SUMS.txt 2>/dev/null || sha256sum ./* > SHA256SUMS.txt )

ls -lh "$OUT/bin"
echo "ffmpeg ${VERSION} ready in ${OUT}/bin"
