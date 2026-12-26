#!/bin/sh
set -eu
mkdir -p .cache/tmp
export GOCACHE="$PWD/.cache/go" TMPDIR="$PWD/.cache/tmp" GOTOOLCHAIN=local GOTELEMETRY=off CGO_ENABLED=0
GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o src/menu .
python3 -B build.py
go test -count=1 -v .
python3 -B -m unittest -v
file=$(python3 -B -c 'import build; print(build.out.name)')
(cd dist && shasum -a 256 -c "$file.sha256")
