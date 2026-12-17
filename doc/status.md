# Status

Current progress snapshot — the narrative complement to `bd status`. Refresh on
any status change and during each [wiki-lint](runbooks/wiki-lint.md) pass. For
the live work queue, run `bd ready` and `bd status`.

_Last updated: 2026-12-17_

## In progress

- None (`synology-csi-oss-cutover` is now unblocked and ready to start).

## Done recently

- Completed `synology-csi-oss-ci` ([plan](plans/2026-12-17-synology-csi-oss-ci.md)):
  - Added SHA-pinned `.github/workflows/ci.yml` and
    `.github/workflows/release.yml` with least-privilege permissions, BuildKit
    SBOM + `provenance: mode=max`, `actions/attest-build-provenance`, and
    GitHub Release creation.
  - Updated `README.md` and `THREAT_MODEL.md` with GHCR pull, digest pinning,
    and attestation verification commands.
  - Verified full-history anonymization/secret scan, `pre-commit`, `R1` gate,
    and green GitHub Actions CI run `50155042991` on `main` (`f0c88cc`).
  - Tagged and published `v1.4.0-alpine.1` (Release run `50155970757`) to
    `ghcr.io/krystianmarek/synology-csi@sha256:8fdee575e359190a7d6c47c2d924f127d555f6e70d4061a56f770ad8edb4fc00`
    (`v1.4.0-alpine.1`, `v1.4.0-alpine`, `sha-f0c88cc`; no `latest`).
  - Verified public unauthenticated pulls for `linux/amd64` and `linux/arm64`,
    runtime smoke test, and `gh attestation verify` against owner
    `KrystianMarek`.
- Completed `synology-csi-oss-extract` ([plan](plans/2026-12-17-synology-csi-oss-extract.md)):
  - Extracted root multi-arch Alpine `Dockerfile` (pinned upstream `v1.4.0`
    `02af05d973c19cf7b91802452afe7271bd6a7400`, OCI labels, `/licenses/`).
  - Extracted and anonymized `patches/0001-iscsi-portal-host-and-blockdev.patch`
    (RFC 5737 IPs) and added `pkg/utils/hostexec/hostexec_test.go` unit tests to
    `patches/0002-hostexec-container-fallback.patch`.
  - Added Apache-2.0 `NOTICE`, generic OSS `README.md`, and updated
    `THREAT_MODEL.md`.
  - Replaced Go starter template with stdlib `cmd/patchaudit` +
    `internal/patchaudit` (`dist/synology-csi-audit`) and verified `go test`,
    `factory-gate probe`, `R1`, isolated `R2`, multi-arch `docker buildx`, and
    `pre-commit`.

## Blocked / waiting

- None.

## Next up

- `synology-csi-oss-cutover` — cut over downstream cluster manifests to
  `ghcr.io/krystianmarek/synology-csi:1.4.0@sha256:b5ef08434850096285ed4437fb220dedbf9cd63e6941761a2fdb77193512d599`
  and retire the legacy in-tree build.

## Related

- [goals.md](goals.md) · [log.md](log.md) · [index.md](index.md)
