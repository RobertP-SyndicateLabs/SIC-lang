# AIC.2c: isolated SIC Agent Skill prototype

Not installed, published as a skill, distributed, enabled, or evaluated
with an AI. The candidate folder is sic-authoring/. Its sole purpose is
factual assistance for explicitly SIC-related tasks.

Agent Skills specification: https://agentskills.io/specification.
Reference implementation: https://github.com/agentskills/agentskills,
commit 83021e2be457a9b6679148719c1f6074f0ad975e.
Validation dependencies: Python >=3.11, strictyaml 1.7.3,
python-dateutil 2.9.0.post0, six 1.17.0.

Reproduction expects an already approved local SIC Git repository with
the exact main and AIC.1b commits, pinned Go 1.26.4 executable, clean
pinned Agent Skills reference checkout and directory containing the
validator dependencies. No installation is performed by the skill or
runner; no network is required after these inputs are available.
Run in an isolated disposable location:

```sh
bash reproduce.sh /path/to/SIC-lang /path/to/go /path/to/agentskills /path/to/deps /new/output
```

The runner builds maintained CLI and research-only AIC.1b CHECK from the
pinned source, verifies the AIC.1b file manifest, performs regression and
vet, and compares the new deterministic qualification log. It executes only
bundled synthetic fixtures; never substitute untrusted source into this
test runner. It makes no claim of general execution isolation or sandbox
security. No runtime or maintained repository changes.
