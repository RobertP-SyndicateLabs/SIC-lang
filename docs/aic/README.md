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
does not check Runic-specific WORK eligibility or the separate stream
profile's admission contract, nor execute an actual invocation to test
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

The baseline fields pin the qualified language/runtime source snapshot
before the additive adapter, not a self-referential commit of the binary
or its eventual merge. The manifest hash binds the exact capability
object. Changes to qualified authority content or the AIC manifest require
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
