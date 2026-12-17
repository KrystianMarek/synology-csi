# Plan: CI/CD and Public GitHub + GHCR Multi-Arch Release Pipeline (`synology-csi-oss-ci`)

- **Ticket:** `synology-csi-oss-ci` (parent epic: `synology-csi-oss`)
- **Status:** Complete
- **Date:** 2026-12-17
- **Target GitHub repository:** `https://github.com/KrystianMarek/synology-csi` (verified `PUBLIC`, remote `github` configured)
- **Target OCI image:** `ghcr.io/krystianmarek/synology-csi`

## Objective

Set up automated GitHub Actions CI and multi-arch (`linux/amd64` + `linux/arm64`)
GHCR release publishing with OCI SBOM and SLSA build provenance attestations,
perform a final full-history anonymization and secret audit before the first
public push, publish initial release `v1.4.0-alpine.1`, and verify
unauthenticated public pulls for both architectures.

## Scope

### Included

1. **Final Pre-Publish Anonymization & Secret Audit:**
   - Verify full git history (`git log --all -p`) and working tree contain zero
     internal domains, hostnames, RFC 1918 site IPs, or credentials (already
     clean in read-only pre-check; re-verify right before first push to
     `github`).
   - Enforce dual-remote discipline: push only `main` and release tags to
     `github`; keep `bd dolt push` (`refs/dolt/data`) exclusively on `origin`.
2. **PR & `main` CI Workflow (`.github/workflows/ci.yml`):**
   - Triggers: `pull_request`, `push` to `main`, and `workflow_dispatch`.
   - Least-privilege permissions: `contents: read`.
   - Concurrency group canceling superseded PR runs.
   - Pin all third-party GitHub Actions to full 40-character commit SHAs with
     version comments.
   - Jobs:
     - `audit-and-test`: checks `gofmt`, `go vet ./...`, `golangci-lint`,
       `go test -race ./...`, and builds/executes
       `./dist/synology-csi-audit --root .`.
     - `upstream-patches-test`: reads `UPSTREAM_REF` from `Dockerfile`, fetches
       the pinned `SynologyOpenSource/synology-csi` commit, applies
       `patches/*.patch` with strict `git apply`, and runs
       `go test -v -race ./pkg/...`.
     - `build-multiarch` (depends on both test jobs): sets up QEMU + Buildx,
       builds `linux/amd64,linux/arm64` (`push: false`, GHA build cache), and
       runs a native-arch `--load` container smoke test checking `uid=1000`,
       `/synology-csi-driver --help` (`--blockdev-path`), `/licenses/LICENSE`,
       `/licenses/NOTICE`, `/usr/sbin/chroot`, and bundled storage tools.
3. **Tag / Release Workflow (`.github/workflows/release.yml`):**
   - Triggers: `push` on tags matching `v*.*.*-alpine.*` (for example
     `v1.4.0-alpine.1`).
   - Minimal explicit permissions:
     - `contents: write` (create GitHub Release with manifest digest and notes),
     - `packages: write` (publish multi-arch image to GHCR via `GITHUB_TOKEN`),
     - `id-token: write` and `attestations: write` (GitHub OIDC build
       provenance attestation).
   - Pin all third-party Actions to full 40-character commit SHAs.
   - Jobs:
     - `verify`: re-runs `patchaudit`, Go unit tests, and upstream patch tests
       at the tagged commit before publishing.
     - `publish` (depends on `verify`):
       - Authenticates to `ghcr.io` with `docker/login-action` using
         `github.actor` and `secrets.GITHUB_TOKEN` (no PAT required).
       - Generates clean version tags (`v1.4.0-alpine.1`, `v1.4.0-alpine`,
         `sha-<short>`) and OCI labels via `docker/metadata-action`.
       - Builds and pushes multi-arch `linux/amd64,linux/arm64` images with
         `docker/build-push-action` (`push: true`, `sbom: true`,
         `provenance: mode=max`).
       - Attaches GitHub build provenance via `actions/attest-build-provenance`
         bound to `ghcr.io/krystianmarek/synology-csi` and the pushed index
         digest.
       - Publishes a GitHub Release containing the immutable digest
         (`ghcr.io/krystianmarek/synology-csi@sha256:...`), upstream commit
         pin, and verification commands.
4. **Documentation & Verification Updates:**
   - Update `README.md` with published GHCR image coordinates, digest-pinning
     example, and `gh attestation verify` / multi-arch verification commands.
   - Update `THREAT_MODEL.md` with GitHub Actions OIDC, SHA-pinned Actions, and
     GHCR attestation supply-chain controls.
5. **Initial Release & Public Pull Verification:**
   - Push `main` to `origin` and `github`; confirm `ci.yml` passes on GitHub
     Actions.
   - Create annotated tag `v1.4.0-alpine.1` and push to `origin` and `github`;
     confirm `release.yml` succeeds.
   - Ensure `ghcr.io/krystianmarek/synology-csi` package visibility is set to
     **Public** (on personal GitHub accounts, a brand-new GHCR package may
     require one-time confirmation in Package Settings).
   - Verify unauthenticated public pull of both `linux/amd64` and `linux/arm64`
     digests using an isolated empty `DOCKER_CONFIG` directory (no stored
     credentials), plus `gh attestation verify`.

### Excluded

- Downstream Kubernetes cluster manifest cutover and retirement of the legacy
  in-tree image build (tracked in `synology-csi-oss-cutover`).

## Open Decisions to Confirm on Approval

1. **Tagging scheme:** Publish immutable release tag (`v1.4.0-alpine.1`),
   upstream-minor rolling tag (`v1.4.0-alpine`), and commit tag (`sha-<short>`),
   without a floating `latest` tag (recommended for digest-pinned Kubernetes
   deployments). Let me know if you also want `latest`.
2. **Initial release tag:** Proceed with `v1.4.0-alpine.1` once `ci.yml` is
   green on `github` `main`.

## Tasks

- [x] Open worktree `.worktrees/synology-csi-oss-ci` via `bd worktree create`.
- [x] Add `.github/workflows/ci.yml` with SHA-pinned Actions and multi-arch
      verification + smoke test.
- [x] Add `.github/workflows/release.yml` with SHA-pinned Actions, GHCR push,
      OCI SBOM/provenance, `actions/attest-build-provenance`, and GitHub
      Release creation.
- [x] Update `README.md` and `THREAT_MODEL.md` with GHCR pull, digest-pinning,
      and attestation verification guidance.
- [x] Run local quality gates (`pre-commit run --all-files`,
      `./dist/synology-csi-audit --root .`, `factory-gate verify --tier R1`,
      and full-history anonymization/secret scan).
- [x] Merge to `main`, push to `origin` and `github`, and confirm `ci.yml`
      passes on GitHub Actions (run `50155042991`).
- [x] Create and push annotated tag `v1.4.0-alpine.1` to `origin` and `github`,
      and confirm `release.yml` completes (run `50155970757`, digest
      `sha256:8fdee575e359190a7d6c47c2d924f127d555f6e70d4061a56f770ad8edb4fc00`).
- [x] Confirm GHCR package visibility is **Public** and verify unauthenticated
      pull of both `linux/amd64` and `linux/arm64` digests + attestation
      verification (`gh attestation verify`).
- [x] Update wiki (`doc/status.md`, `doc/goals.md`, `doc/log.md`,
      `doc/plans/README.md`, this plan), tear down worktree, close
      `synology-csi-oss-ci`, and push `bd dolt push`.

## Milestones

1. **CI workflows merged and green:** Both `.github/workflows/ci.yml` and
   `.github/workflows/release.yml` land cleanly on `main` and `ci.yml` passes on
   GitHub Actions.
2. **Initial release published:** Tag `v1.4.0-alpine.1` builds and publishes
   signed/attested `linux/amd64` + `linux/arm64` images to
   `ghcr.io/krystianmarek/synology-csi`.
3. **Unauthenticated public pull verified:** Clean credential-free pulls of both
   architecture digests and attestation verification succeed, unblocking
   `synology-csi-oss-cutover`.

## Dependencies

- Completed `synology-csi-oss-extract` (merged at `9afcb2a`).
- Public GitHub repository `KrystianMarek/synology-csi` and configured `github`
  SSH remote (verified).
- One-time manual flip of GHCR package visibility to Public if GitHub defaults
  the first personal container package to Private.

## Success Criteria

- Full git history and tracked files pass anonymization and secret scanning with
  zero internal references.
- `.github/workflows/ci.yml` passes on `github` `main`.
- `.github/workflows/release.yml` succeeds on tag `v1.4.0-alpine.1`, publishing
  a multi-arch manifest list (`linux/amd64` + `linux/arm64`) with OCI labels,
  SBOM, and build provenance attestations.
- Unauthenticated `docker pull` / manifest inspection succeeds for both
  `linux/amd64` and `linux/arm64` digests from
  `ghcr.io/krystianmarek/synology-csi:v1.4.0-alpine.1`.

## Related

- [Plans Index](README.md) · [Overview](../overview.md) · [Goals](../goals.md) · [Status](../status.md) · [Log](../log.md)
- [2026-12-17-synology-csi-oss-extract.md](2026-12-17-synology-csi-oss-extract.md)
- [AGENTS.md](../../AGENTS.md) · [AGENTS.engineering.md](../../AGENTS.engineering.md)
