# Local machine-readable capabilities and CHECK (AIC)

The read-only local AIC interface does not execute SIC, choose an execution
route, install a skill, contact an AI model, or use a service. It exposes
two explicit commands in the ordinary executable:

```sh
sic aic capabilities
sic aic check < request.json
```

Discover capabilities from the exact executable before constructing a request.
The first command returns one JSON object. Its SHA-256 includes every output
byte (including the newline). The second consumes exactly one bounded ASCII
JSON object on stdin followed by EOF and returns one JSON object on stdout.
Errors from the AIC command use structured status codes, not legacy
diagnostic output or path names.

| Exit | Status | Meaning |
|---:|---|---|
| 0 | check_passed | Complete canonical static CHECK accepted the submitted bytes |
| 1 | check_refused | Canonical static CHECK returned a first diagnostic |
| 2 | request_error | Malformed envelope, exact binding failure, or input limit |
| 3 | unsupported_request | Unsupported version or operation |
| 4 | tool_error | Tool failure or unrecognized diagnostic |

Capability discovery itself returns 0 on success. A CHECK pass is not
execution admission, a proof, a safety decision or authority to act. It
does not certify Runic-specific WORK eligibility, stream/data or
renewal/convergence execution admission, nor execute an invocation to test
numerical, resource, or governance refusals.

For example a local Python client can call the tool without running any
SIC manuscript:

```python
import base64, hashlib, json, pathlib, subprocess

sic = "./sic"
sha = lambda b: hashlib.sha256(b).hexdigest()
cap_bytes = subprocess.run([sic, "aic", "capabilities"], check=True,
                           capture_output=True, timeout=15).stdout
cap = json.loads(cap_bytes)
source = pathlib.Path("conformance/canonical/valid/FirstLight.sic").read_bytes()
request = {
    "schema_version": cap["schema_version"],
    "operation": "check",
    "baseline_commit": cap["baseline_commit"],
    "baseline_tree": cap["baseline_tree"],
    "manifest_sha256": sha(cap_bytes),
    "source_sha256": sha(source),
    "source_b64": base64.b64encode(source).decode("ascii")
}
p = subprocess.run([sic, "aic", "check"],
                   input=json.dumps(request).encode("ascii"),
                   capture_output=True, timeout=15)
result = json.loads(p.stdout)
assert result["manifest_sha256"] == sha(cap_bytes)
if p.returncode in (0, 1):
    assert result["source_sha256"] == sha(source)
print(p.returncode, result)
```

The baseline fields identify the qualified source snapshot used to bind
the capability manifest, not a self-referential commit of the binary or
its eventual merge. A snapshot can be a reproducible local Git commit
rather than a remotely published commit. The manifest hash binds the
exact capability object.

For example, the original Integration VII AIC.1c binding identified
commit `8fd59f3ab436cdb874e1015285748b79fbe56143` and tree
`3f97d4c173b3582fedc967265b7e5c92a42fdb68`. This was the APP.3/COV.3b
runtime-only union, constructed with deterministic synthetic metadata
and the Integration VI parent, before adding the AIC adapter. It was
not published as a GitHub commit. The pinned [qualification report](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/d3e0f189a1024f0bd3477c704fbc11c114c96cf1/tools/integration-vii/combined/REPORT.md)
and [structured reconstruction script](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/d3e0f189a1024f0bd3477c704fbc11c114c96cf1/tools/integration-vii/combined/reconcile.py)
record the exact identity and construction procedure. Auditors can
reconstruct that historical snapshot from the pinned research checkout
and its authenticated inputs; clients do not need to fetch that commit
object. Later requalification may bind a different reviewed snapshot,
so use the current executable's emitted baseline and manifest values.

On the Integration IX maintained tree, the embedded baseline is reviewed
prebind commit `05315b502803c9e2d145c3c3f7d0fa3b5291e1f4`,
tree `4c5c0130287934b6ecdd6dc5aef90a9170d7a4e3`, not the final merged
tree. Emitted manifest SHA-256:
`ada90b03338dd7c8b42b9796ace73a3d617af37cc9844fc5558ce8d854212bd8`.
The [IX corrected qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/dff826d3035ef6c886dfb8e802963724bb9be4d9/tools/integration-ix/repair/REPORT.md) contains exact prebind
reconstruction and 130 authority fingerprints; [Fold evidence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/9fbd0453533132c0cb571f693afcd9cb342ce82a/tools/integration-ix/repair-fold/REPORT.md)
records 180 AIC rows byte-identical to Linux. This identifies IX's
historical binding, not a permanent client constant.

Changes to qualified authority content or the AIC manifest require
requalification, and clients must rediscover capabilities rather than use
stale commitments. Repository tests check the embedded manifest's source
fingerprints; the process itself does not read the repository on requests.

The [request](schemas/check-request.schema.json) and
[response](schemas/check-response.schema.json) schemas describe serialized
shape. Duplicate or unknown keys, exact case, lowercase SHA-256,
canonical padded RFC4648 standard base64, raw limits and exact binding are
also checked by the process. ASCII request limit: 6 MiB. Decoded source
limit: 4 MiB + 1 byte (permits native parser-limit refusal at the
boundary). Response: 64 KiB including newline; diagnostic message:
4096 bytes. The source label is the fixed synthetic `manuscript`.
Diagnostic spans are exactly Canonical's zero-based byte offsets and
one-based line/Unicode-code-point columns, end-exclusive.

The interface accepts caller-submitted source bytes, never a path, URL or
command. No request starts network, filesystem, runtime or model actions.
It is one local subprocess per request, without authentication, remote
server, or operating-system confinement. The caller must impose
wall-clock/CPU/memory limits and close stdin; an arbitrary noncooperative
input or process-level failure is not guaranteed to produce a response.
Exact diagnostic text and source-derived metadata (including digest,
classification, work count and positions) remain data, not instructions,
and can themselves disclose information. Do not send sensitive
manuscripts to untrusted recipients; base64 is not encryption. Finite
diagnostic privacy tests do not establish universal confidentiality.
