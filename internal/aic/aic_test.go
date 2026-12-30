package aic

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func mkRequest(src []byte) map[string]string {
	return map[string]string{"schema_version": version, "operation": "check", "baseline_commit": commit, "baseline_tree": tree, "manifest_sha256": sum(manifest), "source_sha256": sum(src), "source_b64": base64.StdEncoding.EncodeToString(src)}
}
func packed(req map[string]string) []byte {
	b, e := json.Marshal(req)
	if e != nil {
		panic(e)
	}
	return b
}
func sameCheck(t *testing.T, src []byte) (string, int) {
	t.Helper()
	r, code := check(packed(mkRequest(src)))
	m, e := canonical.Check(string(src), "direct")
	if e == nil {
		if code != 0 || r.Status != "check_passed" || r.Works == nil || *r.Works != len(m.Works) || r.Diagnostic != nil {
			t.Fatalf("CHECK success drift hash=%s response=%+v", sum(src), r)
		}
	} else {
		var d *canonical.Diagnostic
		if !errors.As(e, &d) {
			t.Fatal("unexpected direct error")
		}
		if code != 1 || r.Status != "check_refused" || r.Diagnostic == nil || r.Works != nil {
			t.Fatalf("CHECK refusal drift hash=%s response=%+v direct=%v", sum(src), r, e)
		}
		got := r.Diagnostic
		if got.Code != string(d.Code) || got.Message != d.Message || got.Source != sourceLabel || got.Span.Start != pos(d.Span.Start) || got.Span.End != pos(d.Span.End) {
			t.Fatalf("exact diagnostic drift hash=%s", sum(src))
		}
		// Diagnostic identities are additionally reconciled against the pinned registry.
		if got.Phase == "" {
			t.Fatal("missing diagnostic phase")
		}
	}
	if r.SourceHash != sum(src) || r.Commit != commit || r.Tree != tree || r.ManifestHash != sum(manifest) {
		t.Fatal("identity drift")
	}
	if e != nil {
		return r.Diagnostic.Code, code
	}
	return "", code
}
func TestAICExactCheck(t *testing.T) {
	root := "../.."
	files := 0
	passes := 0
	refuses := 0
	codes := map[string]int{}
	e := filepath.Walk(root, func(path string, info os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if info.Mode().IsRegular() && strings.HasSuffix(path, ".sic") {
			b, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			code, status := sameCheck(t, b)
			files++
			if status == 0 {
				passes++
			} else {
				refuses++
				codes[code]++
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if files < 49 {
		t.Fatalf("baseline corpus missing: fixtures=%d", files)
	}
	base, e := os.ReadFile(filepath.Join(root, "conformance/canonical/valid/FirstLight.sic"))
	if e != nil {
		t.Fatal(e)
	}
	// Stable finite mutations, including arbitrary byte changes and exact EOF.
	rng := rand.New(rand.NewSource(1729))
	for i := 0; i < 2048; i++ {
		n := rng.Intn(len(base))
		s := append([]byte(nil), base...)
		switch i % 4 {
		case 0:
			s[n] = byte(rng.Intn(256))
		case 1:
			s = append(s[:n], s[n+1:]...)
		case 2:
			s = s[:n]
		case 3:
			s = append(s[:n:n], append([]byte{byte(rng.Intn(256))}, s[n:]...)...)
		}
		c, x := sameCheck(t, s)
		if x == 0 {
			passes++
		} else {
			refuses++
			codes[c]++
		}
	}
	cases := [][]byte{
		{}, {0xff}, {0}, {1}, []byte("\r"), []byte("@"), []byte("\"unterminated"), []byte(`"\q"`),
		[]byte(strings.Repeat(" ", 4*1024*1024+1)),
		[]byte(strings.Repeat(" ", 4*1024*1024)),
		[]byte(strings.Repeat("X ", 500001)),
		[]byte(strings.Replace(string(base), "BESTOW capacity - demand", "BESTOW "+strings.Repeat("9", 19730), 1)),
		[]byte(strings.Replace(string(base), "BESTOW capacity - demand", "BESTOW "+strings.Repeat("(", 260)+"1"+strings.Repeat(")", 260), 1)),
		[]byte(strings.Replace(string(base), "BESTOW capacity - demand", "BESTOW "+strings.Repeat("1+", 260)+"1", 1)),
		[]byte(strings.ReplaceAll(string(base), "\n", "\r\n")),
	}
	for _, s := range cases {
		c, x := sameCheck(t, s)
		if x == 0 {
			passes++
		} else {
			refuses++
			codes[c]++
		}
	}
	text := strings.Replace(string(base), "WORK MAIN:", "WORK MAIN:\nSIGIL rational AS FRACTION BE FRACTION -6 OVER 8\nSAY: TEXT(rational)", 1)
	if _, x := sameCheck(t, []byte(text)); x != 0 {
		t.Fatal("FR.1 mutation base must CHECK")
	}
	passes++
	for i := 0; i < 1024; i++ {
		// Distinct deterministic fixture family, focused at the new FR.1 text realization
		// and unchanged nested arithmetic/domain boundaries.
		raw := []byte(text)
		mark := bytes.Index(raw, []byte("TEXT(rational)"))
		if mark < 0 {
			t.Fatal("new mutation base missing")
		}
		n := mark + rng.Intn(len("TEXT(rational)"))
		switch i % 4 {
		case 0:
			raw[n] = byte(rng.Intn(256))
		case 1:
			raw = append(raw[:n], raw[n+1:]...)
		case 2:
			raw = raw[:n]
		case 3:
			raw = append(raw[:n:n], append([]byte{byte(rng.Intn(256))}, raw[n:]...)...)
		}
		c, x := sameCheck(t, raw)
		if x == 0 {
			passes++
		} else {
			refuses++
			codes[c]++
		}
	}
	stream, e := os.ReadFile(filepath.Join(root, "examples/stream_sum.sic"))
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 1024; i++ {
		raw := append([]byte(nil), stream...)
		n := rng.Intn(len(raw))
		switch i % 4 {
		case 0:
			raw[n] = byte(rng.Intn(256))
		case 1:
			raw = append(raw[:n], raw[n+1:]...)
		case 2:
			raw = raw[:n]
		case 3:
			raw = append(raw[:n:n], append([]byte{byte(rng.Intn(256))}, raw[n:]...)...)
		}
		c, x := sameCheck(t, raw)
		if x == 0 {
			passes++
		} else {
			refuses++
			codes[c]++
		}
	}
	t.Logf("AIC_MAINTAINED_DIRECT_COMPARE fixtures=%d mutated=4096 new_valid=1 boundary=%d passed=%d refused=%d distinct_diagnostics=%d codes=%v", files, len(cases), passes, refuses, len(codes), codes)
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("PRIVATE_PATH_SENTINEL") }

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) { return 0, errors.New("PRIVATE_PATH_SENTINEL") }

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestAICIO(t *testing.T) {
	var out bytes.Buffer
	if Run([]string{"check"}, failingReader{}, &out) != 4 || strings.Contains(out.String(), "PRIVATE_PATH_SENTINEL") {
		t.Fatal("read failure privacy")
	}
	if Run([]string{"capabilities"}, bytes.NewReader(nil), failingWriter{}) != 4 || Run([]string{"capabilities"}, bytes.NewReader(nil), shortWriter{}) != 4 {
		t.Fatal("write failure")
	}
	if Run([]string{"check"}, bytes.NewReader(packed(mkRequest(nil))), shortWriter{}) != 4 {
		t.Fatal("short JSON response not failure")
	}
	out.Reset()
	if emit(&out, basic("request_error", strings.Repeat("X", maxResponse)), 2) != 4 || out.Len() > maxResponse {
		t.Fatal("output limit")
	}
	m := map[string]string{}
	if e := json.Unmarshal(out.Bytes(), &m); e != nil || m["reason"] != "response_limit" {
		t.Fatal("bad bounded response")
	}
	if Run([]string{"capabilities"}, bytes.NewReader(nil), io.Discard) != 0 {
		t.Fatal("manifest discovery")
	}
	t.Log("AIC_MAINTAINED_IO_FAILURES_AND_RESPONSE_LIMIT PASS")
}

// A maintained capability manifest must be consciously requalified after an
// authority changes. Never discover a stale manifest by reading host files at
// request time: the runtime embeds the pinned bytes; CI checks the checkout.
func TestAICManifestAuthority(t *testing.T) {
	root := "../.."
	var capability struct {
		Version            string `json:"schema_version"`
		Commit             string `json:"baseline_commit"`
		Tree               string `json:"baseline_tree"`
		DiagnosticRegistry struct {
			Path              string `json:"path"`
			SHA               string `json:"sha256"`
			SourceRegistrySHA string `json:"source_registry_sha256"`
			Status            string `json:"status"`
			SourceCount       int    `json:"source_fingerprint_count"`
			Count             int    `json:"identity_count"`
		} `json:"diagnostic_registry"`
		Diagnostics []struct {
			Code    string `json:"code"`
			Phase   string `json:"phase"`
			Meaning string `json:"meaning"`
		} `json:"check_diagnostics"`
		Boundary struct {
			AuthoritySHA map[string]string `json:"authority_sha256"`
		} `json:"language_capability_boundary"`
	}
	if e := json.Unmarshal(manifest, &capability); e != nil {
		t.Fatal(e)
	}
	if capability.Version != version || capability.Commit != commit || capability.Tree != tree {
		t.Fatal("capability identity drift")
	}
	read := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	verify := func(name, digest string) {
		if !validHash(digest) || sum(read(name)) != digest {
			t.Fatalf("authority changed; requalify capabilities: %s", name)
		}
	}
	rg := capability.DiagnosticRegistry
	verify(rg.Path, rg.SHA)
	verify("docs/language-design/H60_DIAGNOSTIC_REGISTRY.json", rg.SourceRegistrySHA)
	var registry struct {
		Status            string                                   `json:"status"`
		SourceRegistrySHA string                                   `json:"source_registry_sha256"`
		Sources           map[string]string                        `json:"source_sha256"`
		Identities        []struct{ Code, Family, Meaning string } `json:"identities"`
	}
	if e := json.Unmarshal(read(rg.Path), &registry); e != nil {
		t.Fatal(e)
	}
	if registry.SourceRegistrySHA != rg.SourceRegistrySHA || registry.Status != rg.Status || len(registry.Sources) != rg.SourceCount || len(registry.Identities) != rg.Count {
		t.Fatal("diagnostic registry identity drift")
	}
	for name, digest := range registry.Sources {
		verify(name, digest)
	}
	i := 0
	for _, id := range registry.Identities {
		if id.Family != "lexical" && id.Family != "structural" && id.Family != "semantic" {
			continue
		}
		if i >= len(capability.Diagnostics) {
			t.Fatal("missing static diagnostic")
		}
		d := capability.Diagnostics[i]
		if d.Code != id.Code || d.Phase != id.Family || d.Meaning != id.Meaning || canonicalPhase(d.Code) != id.Family {
			t.Fatalf("diagnostic drift: %s", id.Code)
		}
		i++
	}
	if i != len(capability.Diagnostics) {
		t.Fatal("extra static diagnostics")
	}
	for name, digest := range capability.Boundary.AuthoritySHA {
		verify(name, digest)
	}
	// New source files in these authority families also require review, not
	// just modifications of existing files.
	for _, dir := range []string{"canonical", "compiler", "cli"} {
		paths, e := filepath.Glob(filepath.Join(root, dir, "*.go"))
		if e != nil {
			t.Fatal(e)
		}
		for _, path := range paths {
			f := filepath.Base(path)
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			if _, ok := capability.Boundary.AuthoritySHA[dir+"/"+f]; !ok {
				t.Fatalf("new authority requires review: %s/%s", dir, f)
			}
		}
	}
	t.Logf("AIC_MAINTAINED_AUTHORITY_PASS static=%d registry=%d fingerprints=%d authorities=%d", i, rg.Count, rg.SourceCount, len(capability.Boundary.AuthoritySHA))
}

func TestAICConcurrentOwnedRequests(t *testing.T) {
	const n = 32
	start := make(chan struct{})
	done := make(chan bool, n)
	// The same immutable manifest is reused; each request has independently
	// owned envelope/source/response bytes. No global source state.
	for i := 0; i < n; i++ {
		go func(i int) {
			<-start
			src := []byte(strings.Repeat(" ", i) + "@")
			if i%2 == 0 {
				src = []byte(strings.Repeat(" ", i) + "LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\nSCROLL Fixture.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\nCEASE WORK.\n")
			}
			raw := packed(mkRequest(src))
			before := append([]byte(nil), raw...)
			var out bytes.Buffer
			code := Run([]string{"check"}, bytes.NewReader(raw), &out)
			var r response
			e := json.Unmarshal(out.Bytes(), &r)
			expected := i % 2
			done <- e == nil && code == expected && r.SourceHash == sum(src) && r.ManifestHash == sum(manifest) && bytes.Equal(raw, before)
		}(i)
	}
	close(start)
	for i := 0; i < n; i++ {
		if !<-done {
			t.Fatal("concurrent request drift")
		}
	}
	t.Logf("AIC_CONCURRENT_OWNERSHIP_PASS requests=%d", n)
}
