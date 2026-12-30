# Historical tag and commit caveats

The historical references below are preserved at their original public Git
identities. Neither a tag name nor an old commit subject proves a qualified
release. Use the [current state](CURRENT_STATE.md) and pinned qualification
reports to select a supported developer preview. Do not rewrite history,
move these tags, or assume a later repair retroactively made an older tree pass.

## Independently reproduced tag findings

Each tag was resolved to its original commit and tested in a separate
detached worktree with Go 1.26.4 on Linux/amd64, using the following commands
(VCS stamping disabled for the disposable checkouts):

```sh
GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off go build -buildvcs=false ./...
GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off go test -buildvcs=false ./...
```

| Tag | Exact target | Build | Default test | Caveat |
|---|---|---|---|---|
| `v0.3-expression` | [4996675](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/49966758ab28dd3c6433fa0105cbed9887600379) | FAIL | FAIL | Undefined token references in compiler/runtime.go, including TOK_OR, TOK_AND and TOK_EQ. |
| `v0.3.0` | [d42b467](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/d42b467db1fa6601c3c810224369a28ff2e049b7) | PASS | FAIL | Default go test rejects redundant TOK_SECONDS condition during vet; historical subject says all examples passing. Current reproduction does not establish that claim. |
| `v0.3.1` | [37cfea4](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/37cfea4e9e3ba350094902ffe23974df47d8d2fe) | PASS | FAIL | Targets a build-artifact ignore change before the substantive v0.3.1 commits; same default-test vet failure. |
| `v0.4.0` | [10c8b34](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/10c8b340556a61a77348d547f71c2749651584f0) | PASS | PASS (no test files) | Target subject identifies v0.3.2 SEALED WORK / SEALED ALTAR. The later v0.4.0 README and semantics updates are not contained in this tag. |

For diagnostic isolation only, repeating the v0.3.0 and v0.3.1 tests with
`-vet=off` succeeded but found no test files in either package. This does
not qualify those tags or waive the current default test/vet gate.

The v0.3.1 substantive changes were committed later at
[3b93ab2](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/3b93ab275f3d1c4169ff708489d7d75eeb833b1c)
and [25f659b](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/25f659bcacdac951dd7a24a39cf5fc3ece00b29d).
The v0.4.0 README update is [c4d7123](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/c4d7123a6d5a04a264fe9c11bd8cd89a52bd7269)
and the later semantics update is
[849bfc2](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/849bfc2d7f25771b41de647ba6530bb01d087706).
These later revisions are history, not proposed replacement tags.
A new qualified release should have a new explicitly authorized identifier.

## Historical commit description

Commit [dfc61d3](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/dfc61d31ae99cfd01c67e8439c1c151619a2cd59)
is titled “SIC: ALTAR v1, CHOIR expansion, entanglement semantics, runtime stability.”
Its actual diff added CHOIR and ENDCHOIR lexical and token definitions
(six inserted source lines including whitespace), replaced the tracked
`sic` program (2,773,724 bytes to 8,253,726 bytes), and added two
zero-byte files (`DEVICE_ID:` and `ENV_NOISE`). The source changes do not
establish the broader features or stability asserted in the subject.
The commit remains intact as part of the published history; subsequent
changes and qualification evidence must support their own claims.

## Author attribution

Historical author identities are preserved in their original commit objects.
A repository mailmap may normalize established aliases for local Git reports;
it does not alter those objects or retroactively establish GitHub contribution
credit. Configure a verified account-associated author identity for future
commits in the actual working repository, avoiding placeholder author emails.
