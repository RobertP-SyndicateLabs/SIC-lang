package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeFixture(t *testing.T, root, path, text string) {
	t.Helper()
	target := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(text), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestInventorySourceIdentity(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "canonical/fixtures.go", `package canonical
// C1-L999
const Invalid = "C1-L001"
const Other = "C1-P002"
const Unknown = "C1-Z777"
var Actual = "C1-L001"
var NonIdentity = "C1-L001 suffix"
`)
	writeFixture(t, root, "canonical/fixtures_test.go", `package canonical
var TestOnly = "C1-R999"
`)
	writeFixture(t, root, "compiler/fixtures.go", `package compiler
var Runtime = "C1-R020"
var Escaped = "C1-R\x30\x32\x30"
`)
	writeFixture(t, root, "cli/fixtures.go", `package cli
var Semantic = "C1-S003"
`)
	r, err := inventory(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"C1-L001", "C1-P002", "C1-R020", "C1-S003", "C1-Z777"}
	families := []string{"lexical", "structural", "runtime", "semantic", "unclassified"}
	if len(r.Identities) != len(want) {
		t.Fatalf("identity count: %v", r.Identities)
	}
	for i, entry := range r.Identities {
		if entry.Code != want[i] || entry.Family != families[i] {
			t.Fatalf("identity mismatch: %v", entry)
		}
	}
	if len(r.Identities[0].References) != 2 ||
		r.Identities[0].References[0].Constant != "Invalid" ||
		r.Identities[0].References[1].Constant != "" ||
		len(r.Identities[2].References) != 2 {
		t.Fatal("literal or declaration inventory changed")
	}
	first, err := registryBytes(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := registryBytes(root)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("inventory is nondeterministic")
	}
	writeFixture(t, root, registryPath, string(first))
	if err := run(root, true); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, root, "compiler/drift.go", `package compiler
var Drift = "C1-R888"
`)
	if err := run(root, true); err == nil {
		t.Fatal("identity drift accepted")
	}
}

func TestInventoryRejectsIncompleteSource(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "canonical/fixtures.go", "package canonical\nvar =")
	if _, err := inventory(root); err == nil {
		t.Fatal("malformed source accepted")
	}
}

func TestRepositoryRegistryCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	if err := run(root, true); err != nil {
		t.Fatal(err)
	}
}
