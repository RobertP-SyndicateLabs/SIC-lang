# Integration VII maintenance — physical Fold correctness

Qualification reported by the Creator, December 30, 2026. This is a redacted
record of the supplied terminal transcript, not a second device execution or
authentication of an independently transferred device archive.

- Candidate commit: `a05537e65a2a29afd2447eed5f054010b776e023`
- Maintained parent: `5bf42de6e7f3c4abba786f612f506f29f0a346b6`
- Candidate tree: `239c3ea3b43518dc13607c7bc3fd7af492293042`
- Maintenance research publication: `3c2f1696f66ebd73846b7b367074e415ed802c67`
- Device: physical Galaxy Fold, Android ARM64, Go 1.26.4, CGO enabled, Python 3.13.13.
- PR: [#11](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/11)
- Linux CI: [run 52790053719](https://github.com/RobertP-SyndicateLabs/SIC-lang/actions/runs/52790053719),
  exact test merge `2baad2dc22ad397aa6acfee6a963d4a1285037f1`,
  tree identical, H7/H68 race=1.

The pinned command verified the HEAD, tree, parent and clean checkout before
qualification; the supplied transcript reports all five package regressions,
H71 differential checks, signal/rebind, 14 integrated tests at CPU=1 and CPU=4,
H67 inventory negative controls, 21 named contracts and 21 rejected decoys,
12 H66 process cases, H68 and H7 correctness PASS. Explicit vet and CLI build
completed. The exact machine-readable AIC process stream matched the Linux
maintenance qualification: 109 CLI comparisons (35 accepted, 74 refused)
and 56 malformed/stale/unsupported controls, total 165. 31 static identities
and 30 registry source hashes matched. The process SHA-256 was
`d3e5ee3d64c8675bb9355a735215a687207c9447385745961c1fce2bfb06742a`.
Single and nested Runic witness results were 35 and -21; file and stdin
stream witnesses each produced 5. The final clean-tree check passed.
Reported device CLI SHA-256:
`61c920e1d5eba1d7a9456c4f21c4cbdd3d4159ed843e0b611735b97776101488`.

```text
H68_QUALIFICATION_PASS commit=a05537e65a2a29afd2447eed5f054010b776e023 race=0
H7_AUTOMATED_PASS revision=a05537e65a2a29afd2447eed5f054010b776e023 race=0 review=pending
AIC_MAINTAINED_PROCESS_PARITY 109 exact CLI comparisons: 35 pass, 74 canonical refusal; 56 malformed/stale/unsupported controls
AIC_MAINTAINED_REGISTRY_MATCH 31 static identities; 30 registry source hashes
AIC_MAINTAINED_FIXED_LABEL_SPAN_AND_NONEXECUTION_PASS
SIC_VII_MAINT_FOLD_CORRECTNESS_PASS
```

Android race detection was not requested; Linux race qualification was
verified from actual CI logs. No performance measurements or claims. Two
independent reviews reported GO for the exact scope. The Creator separately
authorized the redacted record and controlled merge on December 30.
The parser compatibility correction, further commit-hook hardening and
other documentation follow-ups are outside this candidate.
