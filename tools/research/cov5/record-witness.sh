#!/usr/bin/env bash
set -euo pipefail
P="$(cd "$(dirname "$0")";pwd)"
R="$(cd "$1";pwd)"
W="$(cd "$2";pwd)"
python3 - "$P" "$R" "$W" <<'PY'
import json,pathlib,sys
p,r,w=map(pathlib.Path,sys.argv[1:])
(w/"cov5-record-overlay.json").write_text(json.dumps({"Replace":{str(r/"compiler/cov5_record_witness_test.go"):str(p/"record_witness_test.go.in")}}))
PY
cd "$R"
COV5_RECORD_SOURCE="$P/record-specimen.sic" COV5_RECORD_OUTPUT="$W/records.json" go test -overlay "$W/cov5-record-overlay.json" -count=1 -v -run '^TestCOV5(RecordWitness|AuthorityRefusals)$' ./compiler
python3 "$P/records.py" "$P/record-specimen.sic" "$W/records.json"
