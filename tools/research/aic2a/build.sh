#!/bin/bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$1"; out="$2"; go="$3"
test "$("$go" version)" = 'go version go1.26.4 linux/amd64'
test "$(/usr/bin/python3.13 --version)" = 'Python 3.13.5'
test "$(git -C "$repo" rev-parse 5799f03faa4d7e4491b0a76b1af3b824d3070f25^{tree})" = a8d0c3141fdcef23e1568e30e0c44c27472c588a
mkdir -p "$out/work" "$out/bin"
git -C "$repo" archive 5799f03faa4d7e4491b0a76b1af3b824d3070f25 | tar -x -C "$out/work"
mkdir -p "$out/work/tools/research/aic2a-check"
cp "$here/sic-check.go.in" "$out/work/tools/research/aic2a-check/main.go"
cp "$here/native-capabilities.json" "$out/work/tools/research/aic2a-check/capabilities.json"
cp "$here/go-check.go.in" "$out/go-check.go"
cp "$here"/{matched.py,python-check.py,native-capabilities.json} "$out/bin/"
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off GOTELEMETRY=off CGO_ENABLED=0 GOCACHE="$out/cache"
(cd "$out/work"; "$go" build -trimpath -buildvcs=false -pgo=off -o "$out/bin/aic-check" ./tools/research/aic2a-check)
"$go" build -trimpath -buildvcs=false -pgo=off -o "$out/bin/go-check" "$out/go-check.go"
python3 - "$out/bin" <<'PY'
import json,hashlib,pathlib,sys
p=pathlib.Path(sys.argv[1])
names=['aic-check','go-check','python-check.py','matched.py','native-capabilities.json']
m={'schema_version':'sic-aic-matched/1','baseline_commit':'5799f03faa4d7e4491b0a76b1af3b824d3070f25','profile':'ASCII single unit, no explicit imports (empty allowlist)','go':'1.26.4 linux/amd64','python':'3.13.5','source_limit':1048576,'request_limit':2097152,'native_output_limit':65536,'feedback_limit':512,'wall_seconds':10,'cpu_seconds':8,'virtual_address_bytes':2147483648,'cores':1,'sha256':{n:hashlib.sha256((p/n).read_bytes()).hexdigest() for n in names}}
(p/'manifest.json').write_text(json.dumps(m,sort_keys=True,separators=(',',':'))+'\n')
PY
