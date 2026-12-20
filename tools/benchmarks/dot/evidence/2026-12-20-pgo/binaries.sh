#!/usr/bin/env bash
set -euo pipefail
w="$1"
for name in base-cli pgo-cli base.test pgo.test; do
    echo "BINARY $name $(wc -c < "$w/$name") bytes; build ID $(go tool buildid "$w/$name")"
done
if go version -m "$w/base-cli" | grep -q -- '-pgo='; then
    echo 'unexpected PGO in base CLI' >&2
    exit 1
fi
go version -m "$w/pgo-cli" | grep -F -- "-pgo=$w/mixed.pprof" | sed 's@-pgo=.*@-pgo=mixed.pprof@'
if cmp -s "$w/base.test" "$w/pgo.test"; then
    echo 'expected different test binaries' >&2
    exit 1
fi
