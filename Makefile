VERSION ?= 1.0.0

.PHONY: build run test vet shot dist clean

build:
	go build -o FrameEase .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

# Render the window offscreen, for the README and for reviewing a change.
shot:
	go run ./cmd/shot -o docs/screenshot.png

# Portable Windows package with FFmpeg, licences and docs.
dist:
	packaging/make-dist.sh $(VERSION)

clean:
	rm -rf dist FrameEase FrameEase.exe shot.png
