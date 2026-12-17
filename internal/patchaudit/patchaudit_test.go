package patchaudit_test

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/netip"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
	"time"

	"github.com/KrystianMarek/synology-csi/internal/patchaudit"
)

const sampleDockerfile = `# Multi-arch Alpine build
FROM --platform=$BUILDPLATFORM golang:1.21.13-alpine AS builder
ARG UPSTREAM_REF=02af05d973c19cf7b91802452afe7271bd6a7400
FROM alpine:3.21
USER 1000
ENTRYPOINT ["/synology-csi-driver"]
`

const samplePatch = `diff --git a/pkg/example/example.go b/pkg/example/example.go
index 1111111..2222222 100644
--- a/pkg/example/example.go
+++ b/pkg/example/example.go
@@ -1,3 +1,4 @@
 package example
 const mgmt = "192.0.2.10"
+// Example split iSCSI portal
 var portal = "198.51.100.20"
`

func TestUnit_PrivateIPv4Detection(t *testing.T) {
	privateAddrs := []netip.Addr{
		netip.AddrFrom4([4]byte{10, 0, 0, 1}),
		netip.AddrFrom4([4]byte{172, 16, 0, 1}),
		netip.AddrFrom4([4]byte{172, 31, 255, 254}),
		netip.AddrFrom4([4]byte{192, 168, 0, 1}),
		netip.AddrFrom4([4]byte{192, 168, 255, 254}),
	}
	for _, addr := range privateAddrs {
		if !patchaudit.IsPrivateIPv4(addr) {
			t.Errorf("IsPrivateIPv4(%s) = false, want true", addr)
		}
		if patchaudit.IsDocIPv4(addr) {
			t.Errorf("IsDocIPv4(%s) = true, want false", addr)
		}
	}

	docAddrs := []netip.Addr{
		netip.AddrFrom4([4]byte{192, 0, 2, 10}),
		netip.AddrFrom4([4]byte{198, 51, 100, 20}),
		netip.AddrFrom4([4]byte{203, 0, 113, 30}),
	}
	for _, addr := range docAddrs {
		if patchaudit.IsPrivateIPv4(addr) {
			t.Errorf("IsPrivateIPv4(%s) = true, want false", addr)
		}
		if !patchaudit.IsDocIPv4(addr) {
			t.Errorf("IsDocIPv4(%s) = false, want true", addr)
		}
	}

	if patchaudit.IsPrivateIPv4(netip.MustParseAddr("2001:db8::1")) {
		t.Error("IPv6 documentation address unexpectedly classified as private IPv4")
	}
}

func TestUnit_ParseDockerfile(t *testing.T) {
	ref, findings := patchaudit.ParseDockerfile(sampleDockerfile)
	if ref != "02af05d973c19cf7b91802452afe7271bd6a7400" {
		t.Fatalf("unexpected upstream ref: %q", ref)
	}
	if len(findings) != 0 {
		t.Fatalf("expected zero findings, got %+v", findings)
	}

	bad := "FROM golang:1.21-alpine AS builder\nARG UPSTREAM_REF=v1.4.0\nFROM alpine:latest\n"
	_, badFindings := patchaudit.ParseDockerfile(bad)
	if len(badFindings) < 2 {
		t.Fatalf("expected pin and runtime findings, got %+v", badFindings)
	}
}

func TestComponent_ValidatePatchAndAuditFS(t *testing.T) {
	fsys := fstest.MapFS{
		"Dockerfile": {Data: []byte(sampleDockerfile)},
		"patches/0001-iscsi-portal-and-flag.patch": {Data: []byte(samplePatch)},
		"README.md": {Data: []byte("# Example\nPortal: 198.51.100.20\nPath: /usr/local/sbin\n")},
	}

	report, err := patchaudit.AuditFS(fsys)
	if err != nil {
		t.Fatalf("AuditFS failed: %v", err)
	}
	if report.Status != "ok" || report.PatchCount != 1 || len(report.Findings) != 0 {
		t.Fatalf("unexpected report: %+v", report)
	}

	badHunk := `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -1,3 +1,5 @@
 line1
+line2
`
	hunkFindings := patchaudit.ValidatePatch("0001-bad-hunk.patch", badHunk)
	foundMismatch := false
	for _, f := range hunkFindings {
		if f.Rule == "hunk-line-count" {
			foundMismatch = true
		}
	}
	if !foundMismatch {
		t.Fatalf("expected hunk-line-count finding, got %+v", hunkFindings)
	}
}

func TestFunctional_RoundTripJSON(t *testing.T) {
	fsys := fstest.MapFS{
		"Dockerfile": {Data: []byte(sampleDockerfile)},
		"patches/0001-iscsi-portal-and-flag.patch": {Data: []byte(samplePatch)},
	}
	report, err := patchaudit.AuditFS(fsys)
	if err != nil {
		t.Fatalf("AuditFS error: %v", err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	var decoded patchaudit.Report
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if !reflect.DeepEqual(decoded, report) {
		t.Fatalf("round-trip mismatch: %+v vs %+v", decoded, report)
	}
}

func TestAcceptance_RepositoryAuditClean(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	report, err := patchaudit.AuditDir(repoRoot)
	if err != nil {
		t.Fatalf("AuditDir(%s) error: %v", repoRoot, err)
	}
	if report.Project != "synology-csi" || report.Status != "ok" {
		t.Fatalf("repository audit failed: %+v", report)
	}
	if report.PatchCount != 2 || len(report.Findings) != 0 {
		t.Fatalf("unexpected repository audit counts: %+v", report)
	}
}

func TestRegression_HygieneRejectsPrivateAndAllowsDocAndUsrLocal(t *testing.T) {
	syntheticPrivate := fmt.Sprintf("%d.%d.%d.%d", 192, 168, 0, 55)
	badText := "host=" + syntheticPrivate + " domain=nas.internal path=/usr/local/bin"
	findings := patchaudit.ScanTextHygiene("patches/0001-test.patch", badText)
	if len(findings) != 2 {
		t.Fatalf("expected exactly 2 findings (private-ipv4 + private-domain), got %+v", findings)
	}

	cleanText := "mgmt=192.0.2.10 portal=198.51.100.20 alt=203.0.113.30 cmd=local:/sbin/blockdev path=/usr/local/sbin"
	cleanFindings := patchaudit.ScanTextHygiene("patches/0002-test.patch", cleanText)
	if len(cleanFindings) != 0 {
		t.Fatalf("expected zero findings on RFC 5737 / local: / /usr/local paths, got %+v", cleanFindings)
	}
}

func TestProperty_RFC1918AndRFC5737Disjoint(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 500; i++ {
		var octets [4]byte
		binary.BigEndian.PutUint32(octets[:], rng.Uint32())
		addr := netip.AddrFrom4(octets)
		if patchaudit.IsPrivateIPv4(addr) && patchaudit.IsDocIPv4(addr) {
			t.Fatalf("address %s classified as both RFC 1918 and RFC 5737", addr)
		}
	}
}

func FuzzValidatePatch(f *testing.F) {
	f.Add("0001-example.patch", samplePatch)
	f.Add("bad.txt", "")
	f.Add("0002-test.patch", "diff --git a/x b/x\n@@ -1,1 +1,1 @@\n-a\n+b\n")
	f.Fuzz(func(t *testing.T, name string, body string) {
		findings := patchaudit.ValidatePatch(name, body)
		for _, finding := range findings {
			if finding.Rule == "" || finding.Message == "" {
				t.Fatalf("empty rule or message in finding: %+v", finding)
			}
		}
	})
}

func BenchmarkAuditDir(b *testing.B) {
	fsys := fstest.MapFS{
		"Dockerfile": {Data: []byte(sampleDockerfile)},
		"patches/0001-iscsi-portal-and-flag.patch": {Data: []byte(samplePatch)},
	}
	for i := 0; i < b.N; i++ {
		report, err := patchaudit.AuditFS(fsys)
		if err != nil || report.Status != "ok" {
			b.Fatalf("unexpected benchmark result: %+v %v", report, err)
		}
	}
}

func TestPerformance_AuditBudget(t *testing.T) {
	fsys := fstest.MapFS{
		"Dockerfile": {Data: []byte(sampleDockerfile)},
		"patches/0001-iscsi-portal-and-flag.patch": {Data: []byte(samplePatch)},
	}
	start := time.Now()
	for i := 0; i < 200; i++ {
		report, err := patchaudit.AuditFS(fsys)
		if err != nil || report.Status != "ok" {
			t.Fatalf("unexpected result: %+v %v", report, err)
		}
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("performance budget exceeded: %v", elapsed)
	}
}

func TestIntegration_CompiledBinary(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	binPath := filepath.Join(repoRoot, "dist", "synology-csi-audit")
	cmd := exec.Command(binPath, "--root", repoRoot)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("binary execution failed: %v", err)
	}
	var got patchaudit.Report
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid JSON from binary: %v (%s)", err, string(out))
	}
	if got.Project != "synology-csi" || got.Status != "ok" || got.PatchCount != 2 {
		t.Fatalf("unexpected CLI output: %+v", got)
	}
}
