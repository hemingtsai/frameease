#!/usr/bin/env bash
# Build the portable Windows package: the executable with its icon and version
# metadata, the FFmpeg build, the licences and the docs, zipped into dist/.
#
#   packaging/make-dist.sh [version] [build-number]
set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo 0.0.0)}"
VERSION="${VERSION#v}"
BUILD="${2:-1}"
NAME="FrameEase-${VERSION}-windows-amd64"
DIST="dist/${NAME}"

if [ ! -d packaging/ffmpeg/bin ]; then
	echo "FFmpeg is not unpacked yet; running packaging/fetch-ffmpeg.sh"
	packaging/fetch-ffmpeg.sh
fi

FYNE="$(go env GOPATH)/bin/fyne"
if [ ! -x "$FYNE" ]; then
	echo "installing the fyne packaging tool"
	go install fyne.io/tools/cmd/fyne@latest
fi

echo "building ${NAME}"
rm -rf "$DIST" "dist/${NAME}.zip"
mkdir -p "$DIST/ffmpeg"

CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC="${CC:-x86_64-w64-mingw32-gcc}" \
	"$FYNE" package \
	--src . \
	--os windows \
	--name FrameEase \
	--app-id dev.hemingtsai.frameease \
	--app-version "$VERSION" \
	--app-build "$BUILD" \
	--icon assets/icon.png \
	--release

mv FrameEase.exe "$DIST/"

cp packaging/ffmpeg/bin/*.exe packaging/ffmpeg/bin/*.dll "$DIST/ffmpeg/"
cp packaging/ffmpeg/bin/SHA256SUMS.txt "$DIST/ffmpeg/" 2>/dev/null || true

cp LICENSE NOTICE.md SOURCE-OFFER.md THIRD_PARTY_NOTICES.md README.md "$DIST/"
cp -R licenses "$DIST/licenses"
cp docs/使用说明.txt "$DIST/使用说明.txt"

echo "writing the archive"
( cd dist && zip -qr -9 "${NAME}.zip" "${NAME}" )

if command -v sha256sum >/dev/null 2>&1; then
	( cd dist && sha256sum "${NAME}.zip" > SHA256SUMS )
else
	( cd dist && shasum -a 256 "${NAME}.zip" > SHA256SUMS )
fi

du -sh "dist/${NAME}.zip"
cat "dist/SHA256SUMS"
