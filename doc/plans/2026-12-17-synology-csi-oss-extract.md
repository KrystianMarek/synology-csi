# Plan: Extract, Generalize, and Anonymize `synology-csi` Build (`synology-csi-oss-extract`)

- **Ticket:** `synology-csi-oss-extract` (parent epic: `synology-csi-oss`)
- **Status:** Complete
- **Date:** 2026-12-17
- **Upstream base:** `SynologyOpenSource/synology-csi` `v1.4.0` (commit `02af05d973c19cf7b91802452afe7271bd6a7400`, Apache License 2.0)

## Objective

Extract the multi-arch (`linux/amd64` + `linux/arm64`) Alpine container build and
curated patch series from the downstream source tree into this public-ready
repository with zero private hostnames, internal domains, RFC 1918 site IPs, or
private cluster topology; expand unit-test coverage for both patches; add proper
upstream attribution and OSS documentation; and replace the `ai-assisted-engineering`
Go starter template with a domain-relevant patch-series and anonymization audit
CLI that passes `factory-gate` R1/R2 and `pre-commit` verification.

## Confirmed Decisions

1. **Repository layout:** Root `Dockerfile` + `patches/` layout.
2. **`go.mod` module path:** `github.com/KrystianMarek/synology-csi`.

## Scope

### Included

1. **Multi-arch Alpine `Dockerfile` (repository root):**
   - Two-stage build (`golang:1.21.13-alpine` → `alpine:3.21`) fetching pinned
     upstream commit `02af05d973c19cf7b91802452afe7271bd6a7400`, applying
     `patches/*.patch`, running `go test -v ./pkg/...`, and building a static
     cross-compiled binary (`CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH}`).
   - Runtime storage utilities (`bash`, `btrfs-progs`, `ca-certificates`,
     `cifs-utils`, `coreutils`, `e2fsprogs`, `e2fsprogs-extra`, `iproute2`,
     `nfs-utils`, `nvme-cli`, `util-linux`, `xfsprogs`, `xfsprogs-extra`),
     `/usr/sbin/chroot` symlink fallback, `USER 1000`, OCI metadata labels, and
     `/licenses/LICENSE` + `/licenses/NOTICE`.
2. **Patch 1 — `patches/0001-iscsi-portal-host-and-blockdev.patch`:**
   - Renamed from the legacy site-prefixed filename; preserves `iscsiPortalHost`
     and `--blockdev-path` changes across `main.go`, `pkg/dsm/...`, and
     `pkg/driver/nodeserver.go`.
   - Replaced RFC 1918 LAN IP literals in `pkg/driver/nodeserver_test.go` with
     RFC 5737 documentation IPs (`192.0.2.10`, `198.51.100.20`, `203.0.113.30`).
3. **Patch 2 — `patches/0002-hostexec-container-fallback.patch`:**
   - Preserves `local:` prefix short-circuit in `pkg/utils/hostexec/hostexec.go`.
   - Adds unit tests (`TestHostexec_wrapLocalPrefix`,
     `TestHostexec_CommandLocalFallback`) in
     `pkg/utils/hostexec/hostexec_test.go`.
4. **Upstream attribution, licensing, and OSS docs (`LICENSE`, `NOTICE`, `README.md`, `THREAT_MODEL.md`):**
   - Apache-2.0 `LICENSE` plus `NOTICE` attributing
     `SynologyOpenSource/synology-csi` (`Copyright 2021 Synology Inc.`).
   - Generic public `README.md` with RFC 5737 examples and updated
     `THREAT_MODEL.md`.
5. **Template starter replacement (`cmd/patchaudit/`, `internal/patchaudit/`, `schemas/audit-contract.schema.json`, `gate.toml`, `go.mod`, `mise.toml`):**
   - Stdlib-only Go audit CLI (`dist/synology-csi-audit`) verifying `Dockerfile`
     pinning, unified diff hunk integrity, and OSS anonymization hygiene, wired
     to all `factory-gate` R1/R2 stages and seeded-defect falsifiability probe.

### Excluded

- GitHub Actions CI/CD workflows, GHCR publishing, and OCI attestations
  (`synology-csi-oss-ci`).
- Downstream cluster cutover (`synology-csi-oss-cutover`).

## Tasks

- [x] Create isolated worktree `.worktrees/synology-csi-oss-extract` via
      `bd worktree create` once plan is approved.
- [x] Add `NOTICE` and verify Apache-2.0 `LICENSE` attribution details.
- [x] Create root `Dockerfile` with generalized comments, OCI labels, and
      `/licenses/` inclusion.
- [x] Extract and anonymize `patches/0001-iscsi-portal-host-and-blockdev.patch`
      (RFC 5737 IPs in `nodeserver_test.go`).
- [x] Extract `patches/0002-hostexec-container-fallback.patch` and add
      `pkg/utils/hostexec/hostexec_test.go` unit tests for `local:` handling.
- [x] Verify patches apply cleanly to pinned upstream commit
      `02af05d973c19cf7b91802452afe7271bd6a7400` and `go test -v -race ./pkg/...`
      passes.
- [x] Replace starter Go template (`cmd/`, `internal/core/`, `schemas/`) with
      `cmd/patchaudit/`, `internal/patchaudit/`, and
      `schemas/audit-contract.schema.json`; update `go.mod`, `gate.toml`, and
      `mise.toml`.
- [x] Rewrite `README.md` and update `THREAT_MODEL.md`, `doc/status.md`, and
      `doc/log.md`.
- [x] Run all verification gates (`go test -race`, `golangci-lint`,
      `factory-gate probe`, `factory-gate verify --tier R1`,
      `./ci/verify-isolated.sh R2`, multi-arch `docker buildx build`,
      `pre-commit run --all-files`, and anonymization audit).

## Milestones

1. **Patches & Dockerfile verified:** Complete.
2. **Starter replaced & gates green:** Complete.
3. **OSS docs & anonymization verified:** Complete.

## Dependencies

- Downstream source image directory (read-only).
- Network access to `https://github.com/SynologyOpenSource/synology-csi.git`.
- Local Docker daemon + `buildx` for multi-arch build and `R2` isolated
  verification.

## Success Criteria

- Both patches apply cleanly to upstream commit
  `02af05d973c19cf7b91802452afe7271bd6a7400` and all Go tests in `./pkg/...`
  pass.
- Root `Dockerfile` builds cleanly for `linux/amd64` and `linux/arm64` with
  generalized comments, OCI labels, and `/licenses/` files.
- Zero starter template identifiers and zero private hostnames, internal
  domains, RFC 1918 site IPs, or private cluster references exist anywhere in
  the repository.
- `factory-gate probe`, `factory-gate verify --tier R1`,
  `./ci/verify-isolated.sh R2`, and `pre-commit run --all-files` all pass with
  zero linter suppressions.

## Related

- [Plans Index](README.md) · [Overview](../overview.md) · [Goals](../goals.md) · [Status](../status.md) · [Log](../log.md)
- [AGENTS.md](../../AGENTS.md) · [AGENTS.engineering.md](../../AGENTS.engineering.md)
