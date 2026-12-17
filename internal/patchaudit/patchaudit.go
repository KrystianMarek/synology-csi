// Package patchaudit verifies the repository's Dockerfile upstream pinning,
// unified diff patch integrity, and public open-source anonymization hygiene.
package patchaudit

import (
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Finding describes a single build-hygiene or patch-integrity violation.
type Finding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Report is the structured JSON contract emitted by the patchaudit CLI.
type Report struct {
	Project     string    `json:"project"`
	Status      string    `json:"status"`
	UpstreamRef string    `json:"upstream_ref"`
	PatchCount  int       `json:"patch_count"`
	Patches     []string  `json:"patches"`
	Findings    []Finding `json:"findings"`
}

var (
	rfc1918A = netip.MustParsePrefix("10.0.0.0/8")
	rfc1918B = netip.MustParsePrefix("172.16.0.0/12")
	rfc1918C = netip.MustParsePrefix("192.168.0.0/16")

	rfc5737A = netip.MustParsePrefix("192.0.2.0/24")
	rfc5737B = netip.MustParsePrefix("198.51.100.0/24")
	rfc5737C = netip.MustParsePrefix("203.0.113.0/24")

	upstreamRefRe   = regexp.MustCompile(`^ARG\s+UPSTREAM_REF=([0-9a-f]{40})\s*$`)
	alpineFromRe    = regexp.MustCompile(`^FROM\s+alpine:[0-9]+\.[0-9]+(?:\.[0-9]+)?(?:\s+AS\s+\S+)?\s*$`)
	patchFilenameRe = regexp.MustCompile(`^([0-9]{4})-[a-z0-9][a-z0-9-]*\.patch$`)
	hunkHeaderRe    = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@`)
	ipv4CandidateRe = regexp.MustCompile(`(?:^|[^0-9.])((?:[0-9]{1,3}\.){3}[0-9]{1,3})(?:[^0-9.]|$)`)
	privateHostRe   = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./-])([A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)*\.(?:local|lan|internal|home\.arpa))(?:[^A-Za-z0-9_./-]|$)`)
)

// IsPrivateIPv4 reports whether addr is an RFC 1918 private IPv4 address.
func IsPrivateIPv4(addr netip.Addr) bool {
	if !addr.Is4() {
		return false
	}
	return rfc1918A.Contains(addr) || rfc1918B.Contains(addr) || rfc1918C.Contains(addr)
}

// IsDocIPv4 reports whether addr is an RFC 5737 documentation IPv4 address.
func IsDocIPv4(addr netip.Addr) bool {
	if !addr.Is4() {
		return false
	}
	return rfc5737A.Contains(addr) || rfc5737B.Contains(addr) || rfc5737C.Contains(addr)
}

// ScanTextHygiene scans file contents for RFC 1918 IPv4 addresses and reserved
// private domain suffixes while permitting RFC 5737 documentation addresses.
func ScanTextHygiene(file string, content string) []Finding {
	findings := make([]Finding, 0)
	lines := strings.Split(content, "\n")
	for idx, line := range lines {
		lineNum := idx + 1

		for _, match := range ipv4CandidateRe.FindAllStringSubmatch(line, -1) {
			rawIP := match[1]
			addr, err := netip.ParseAddr(rawIP)
			if err != nil {
				continue
			}
			if IsPrivateIPv4(addr) {
				findings = append(findings, Finding{
					File:    file,
					Line:    lineNum,
					Rule:    "private-ipv4",
					Message: fmt.Sprintf("RFC 1918 private IPv4 address %q is not allowed; use RFC 5737 documentation IPs", rawIP),
				})
			}
		}

		for _, match := range privateHostRe.FindAllStringSubmatch(line, -1) {
			host := match[1]
			findings = append(findings, Finding{
				File:    file,
				Line:    lineNum,
				Rule:    "private-domain",
				Message: fmt.Sprintf("private/local hostname %q is not allowed in public repository artifacts", host),
			})
		}
	}
	return findings
}

// ParseDockerfile validates upstream commit pinning, runtime base image pinning,
// and anonymization hygiene for Dockerfile contents.
func ParseDockerfile(content string) (string, []Finding) {
	findings := make([]Finding, 0)
	upstreamRef := ""
	lastFrom := ""
	lastFromLine := 0

	lines := strings.Split(content, "\n")
	for idx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "ARG UPSTREAM_REF=") {
			if m := upstreamRefRe.FindStringSubmatch(line); m != nil {
				upstreamRef = m[1]
			} else {
				findings = append(findings, Finding{
					File:    "Dockerfile",
					Line:    idx + 1,
					Rule:    "upstream-ref-pin",
					Message: "UPSTREAM_REF must be a 40-character lowercase hexadecimal Git commit SHA",
				})
			}
		}
		if strings.HasPrefix(line, "FROM ") {
			lastFrom = line
			lastFromLine = idx + 1
		}
	}

	if upstreamRef == "" {
		hasPinErr := false
		for _, f := range findings {
			if f.Rule == "upstream-ref-pin" {
				hasPinErr = true
				break
			}
		}
		if !hasPinErr {
			findings = append(findings, Finding{
				File:    "Dockerfile",
				Line:    0,
				Rule:    "upstream-ref-missing",
				Message: "Dockerfile must declare ARG UPSTREAM_REF=<40-char-sha>",
			})
		}
	}

	if lastFrom == "" || !alpineFromRe.MatchString(lastFrom) {
		findings = append(findings, Finding{
			File:    "Dockerfile",
			Line:    lastFromLine,
			Rule:    "runtime-base-pin",
			Message: "final runtime stage must use a version-pinned alpine:<major>.<minor> base image",
		})
	}

	findings = append(findings, ScanTextHygiene("Dockerfile", content)...)
	return upstreamRef, findings
}

// ValidatePatch checks patch naming, unified diff header structure, hunk line
// counts, and anonymization hygiene.
func ValidatePatch(name string, content string) []Finding {
	file := "patches/" + name
	findings := make([]Finding, 0)

	if !patchFilenameRe.MatchString(name) {
		findings = append(findings, Finding{
			File:    file,
			Line:    0,
			Rule:    "patch-filename",
			Message: fmt.Sprintf("patch filename %q must match NNNN-<slug>.patch", name),
		})
	}

	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	diffCount := 0
	hunkCount := 0
	inHunk := false
	wantOld, wantNew := 0, 0
	gotOld, gotNew := 0, 0
	hunkStartLine := 0

	finishHunk := func() {
		if !inHunk {
			return
		}
		if gotOld != wantOld || gotNew != wantNew {
			findings = append(findings, Finding{
				File:    file,
				Line:    hunkStartLine,
				Rule:    "hunk-line-count",
				Message: fmt.Sprintf("hunk counts mismatch: header expects -%d/+%d, body has -%d/+%d", wantOld, wantNew, gotOld, gotNew),
			})
		}
		inHunk = false
	}

	for idx, line := range lines {
		lineNum := idx + 1
		if strings.HasPrefix(line, "diff --git ") {
			finishHunk()
			diffCount++
			continue
		}
		if strings.HasPrefix(line, "@@ ") {
			finishHunk()
			m := hunkHeaderRe.FindStringSubmatch(line)
			if m == nil {
				findings = append(findings, Finding{
					File:    file,
					Line:    lineNum,
					Rule:    "hunk-header",
					Message: "malformed unified diff hunk header",
				})
				continue
			}
			wantOld = parseHunkCount(m[2])
			wantNew = parseHunkCount(m[4])
			gotOld, gotNew = 0, 0
			hunkStartLine = lineNum
			inHunk = true
			hunkCount++
			continue
		}

		if inHunk {
			if strings.HasPrefix(line, `\ No newline at end of file`) {
				continue
			}
			if len(line) == 0 {
				// Empty context line without leading space is invalid in strict unified diffs.
				findings = append(findings, Finding{
					File:    file,
					Line:    lineNum,
					Rule:    "hunk-body",
					Message: "unexpected empty line inside unified diff hunk",
				})
				continue
			}
			switch line[0] {
			case ' ':
				gotOld++
				gotNew++
			case '-':
				gotOld++
			case '+':
				gotNew++
			default:
				findings = append(findings, Finding{
					File:    file,
					Line:    lineNum,
					Rule:    "hunk-body",
					Message: fmt.Sprintf("unexpected line prefix %q inside unified diff hunk", line[:1]),
				})
			}
		}
	}
	finishHunk()

	if diffCount == 0 || hunkCount == 0 {
		findings = append(findings, Finding{
			File:    file,
			Line:    0,
			Rule:    "diff-structure",
			Message: "patch must contain at least one diff --git section and unified diff hunk",
		})
	}

	findings = append(findings, ScanTextHygiene(file, content)...)
	return findings
}

func parseHunkCount(raw string) int {
	if raw == "" {
		return 1
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return -1
	}
	return n
}

// AuditFS validates Dockerfile, patches/*.patch, and top-level public docs inside fsys.
func AuditFS(fsys fs.FS) (Report, error) {
	if fsys == nil {
		return Report{}, errors.New("filesystem must not be nil")
	}

	report := Report{
		Project:  "synology-csi",
		Status:   "ok",
		Patches:  make([]string, 0),
		Findings: make([]Finding, 0),
	}

	dockerfileBytes, err := fs.ReadFile(fsys, "Dockerfile")
	if err != nil {
		return Report{}, fmt.Errorf("read Dockerfile: %w", err)
	}
	ref, dfFindings := ParseDockerfile(string(dockerfileBytes))
	report.UpstreamRef = ref
	report.Findings = append(report.Findings, dfFindings...)

	entries, err := fs.ReadDir(fsys, "patches")
	if err != nil {
		return Report{}, fmt.Errorf("read patches directory: %w", err)
	}

	patchNames := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".patch") {
			continue
		}
		patchNames = append(patchNames, entry.Name())
	}
	sort.Strings(patchNames)

	if len(patchNames) == 0 {
		report.Findings = append(report.Findings, Finding{
			File:    "patches",
			Line:    0,
			Rule:    "patches-empty",
			Message: "patches directory must contain at least one .patch file",
		})
	}

	prevSeq := 0
	for _, name := range patchNames {
		report.Patches = append(report.Patches, name)
		if m := patchFilenameRe.FindStringSubmatch(name); m != nil {
			seq, convErr := strconv.Atoi(m[1])
			if convErr == nil {
				if seq <= prevSeq {
					report.Findings = append(report.Findings, Finding{
						File:    "patches/" + name,
						Line:    0,
						Rule:    "patch-order",
						Message: fmt.Sprintf("patch sequence %04d is not strictly greater than previous %04d", seq, prevSeq),
					})
				}
				prevSeq = seq
			}
		}

		data, readErr := fs.ReadFile(fsys, "patches/"+name)
		if readErr != nil {
			return Report{}, fmt.Errorf("read patches/%s: %w", name, readErr)
		}
		report.Findings = append(report.Findings, ValidatePatch(name, string(data))...)
	}
	report.PatchCount = len(report.Patches)

	for _, docFile := range []string{"README.md", "NOTICE"} {
		data, readErr := fs.ReadFile(fsys, docFile)
		if readErr != nil {
			if errors.Is(readErr, fs.ErrNotExist) {
				continue
			}
			return Report{}, fmt.Errorf("read %s: %w", docFile, readErr)
		}
		report.Findings = append(report.Findings, ScanTextHygiene(docFile, string(data))...)
	}

	sort.Slice(report.Findings, func(i, j int) bool {
		a, b := report.Findings[i], report.Findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})

	if len(report.Findings) > 0 {
		report.Status = "error"
	}
	return report, nil
}

// AuditDir runs AuditFS on the local directory rootDir.
func AuditDir(rootDir string) (Report, error) {
	if strings.TrimSpace(rootDir) == "" {
		return Report{}, errors.New("root directory must be non-empty")
	}
	return AuditFS(os.DirFS(rootDir))
}
