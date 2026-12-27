#!/usr/bin/env bash
set -euo pipefail
cd "$1"
{ find canonical compiler tools cli -type f -name '*.go' -print0; printf 'go.mod\0'; if test -f go.sum;then printf 'go.sum\0';fi; } | sort -z | xargs -0 sha256sum
