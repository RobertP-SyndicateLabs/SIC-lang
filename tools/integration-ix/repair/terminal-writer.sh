#!/usr/bin/env bash
set -euo pipefail
P="$(cd "$(dirname "$0")";pwd)";R="$(cd "$1";pwd)";W="$(cd "$2";pwd)"
python3 - "$P" "$R" "$W" <<'PY'
import json,pathlib,sys
p,r,w=map(pathlib.Path,sys.argv[1:])
(w/'terminal-overlay.json').write_text(json.dumps({'Replace':{str(r/'cli/ix_terminal_test.go'):str(p/'final_cli_test.go.in')}}))
PY
cd "$R"
IX_MONITOR="$P/monitor.sic" go test -overlay "$W/terminal-overlay.json" -count=1 -v -run '^TestIXTerminalTelemetryWriter$' ./cli
if [ "$(go env GOHOSTOS)" = linux ] && [ "$(go env CGO_ENABLED)" = 1 ];then
 IX_MONITOR="$P/monitor.sic" go test -race -overlay "$W/terminal-overlay.json" -count=1 -v -run '^TestIXTerminalTelemetryWriter$' ./cli
fi
