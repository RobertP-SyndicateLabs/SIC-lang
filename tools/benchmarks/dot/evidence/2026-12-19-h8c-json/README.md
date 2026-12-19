# H.8c: differential qualification at the integer-array JSON cutoff

Runtime reference: `03bef717f14429489e9a4eadbe999cffd63abe66`.
This change adds maintained Go tests, not a different decoder or
a change to the language. The physical Fold qualification for the
unchanged runtime is [recorded separately](../2026-12-19-h8d-fold/results/fold-native.md).

| Check | What the fixtures establish |
|---|---|
| Exact raw byte cutoffs | Eligible numeric arrays pass the fast admission check at 65,535 and 65,536 bytes, and use the general decoder at 65,537. Non-integer arrays use the general decoder throughout. Typed values, resource totals, callback count and decoder errors agree with the general reader on the same inputs. |
| Resource limits | Nested arrays immediately inside and outside the depth limit agree on both sides of the byte cutoff. The global node limit and the first rejected count agree on the general path; the 64 KiB path cannot exceed the node cap with this ASCII numeric-array grammar. |
| Cancellation and publication | Deterministic callbacks interrupt just before traversal and at each nested node in the three size fixtures. The public execution test checks source-positioned cancellation before later output. No real-time interleaving or scheduling-performance guarantee is claimed. |
| Diagnostics and observations | Across paired boundary inputs, canonical expression evaluation retains the original source span, step count, and observation dependency for success, domain refusal, and depth refusal. |

The general-path comparator invokes the standard-token decoder and
its existing constructors without fast-path selection. Integration
fixtures deliberately differ in trailing JSON whitespace, so the
decoded data and canonical expression span are identical even though
the scalar preflight receives one additional byte in the fallback case.

## Reproduce

```sh
go test -count=1 -v ./compiler -run '^TestH8cJSON'
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./compiler -run '^Test(H8cJSON|StructuredIntegerArrayMatchesGeneralDecoder)'
```

The last command is Linux race-detector evidence, not part of a
physical Android qualification. No merge or release is implied.

Linux Go 1.26.4: [focused tests](results/focused.txt), [full suite](results/full.txt), [vet](results/vet.txt), and [three focused race repetitions](results/race.txt) passed.
