#!/usr/bin/env sh
# Cross-builds the Windows exe from macOS or Linux. Needs Go 1.21+.
set -e
cd "$(dirname "$0")"
cp ../web/index.html index.html
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o RoadwayServiceLifePlanner.exe .
echo "Built $(pwd)/RoadwayServiceLifePlanner.exe"
