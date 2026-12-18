# H.6g-h candidate review

All five legacy surfaces remain in service. H67 records the criteria for
a future separate retirement proposal. Passing tests grants no permission
to remove a surface, change defaults, merge branches or publish a release.

From a clean checkout run bash tools/qualify-h6.sh with Go, Python 3 and
Git installed. On a supported host with a C compiler, set SIC_RACE=1
to include the full race suite. The workflow selects this mode for
candidate pushes under gpt/h6-qualification-*. No phone download is needed
for these Linux runs. Android-specific evidence still requires Android.

The runner checks the decision with a negative control, verifies the
registry, executes the H.6a-f tests and full suite, builds the CLI, checks
its process behavior and runs vet and build. Logs identify commit, tree,
host and Go version. A failure stops qualification. A clean checkout keeps
the reported revision tied to the tested files. The runner never pushes.

For adoption review, collect the exact revision's native and independent
logs, compare outstanding differences with H64 and H67, and record review
and rollback decisions separately. H.7 and Gate I remain open.
