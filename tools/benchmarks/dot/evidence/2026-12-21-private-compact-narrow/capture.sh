#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 2
d="$(cd "$(dirname "$0")" && pwd)"
w="$(cd "$1" && pwd)"
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
for lane in base layout private; do
    case "$lane" in
        base) src="$w/previous/base-src" ;;
        layout) src="$w/wide/private-src" ;;
        private) src="$w/lanes/private-src" ;;
    esac
    cp "$d/capture-test.go.txt" "$src/compiler/dot_capture_bench_test.go"
    (cd "$src"; go test -pgo=off -buildvcs=false -c -o "$w/capture-$lane.test" ./compiler)
done
python3 -B -O "$d/capture.py" "$w" "$2"
