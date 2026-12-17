# Wiki Log

Append-only chronological record of wiki activity. **Newest entries at the top.**

Each entry starts with a consistent prefix so the log is greppable:

```
## [YYYY-MM-DD] <type> | <title>
```

Types: `ingest`, `decision`, `progress`, `lint`.
Timeline: `grep "^## \[" doc/log.md | head`.

---

## [2026-12-17] progress | Published v1.4.0 with short semver GHCR tags

Tagged `v1.4.0` on `1cca54c` and published via Release run `50163235218` to
`ghcr.io/krystianmarek/synology-csi:1.4.0@sha256:b5ef08434850096285ed4437fb220dedbf9cd63e6941761a2fdb77193512d599`
(tags `1.4.0` and `1.4`; no `sha-*` or `sha256-<digest>` tags created).
Verified unauthenticated `linux/amd64` and `linux/arm64` pulls, runtime smoke
test, and `gh attestation verify` against `KrystianMarek`.

## [2026-12-17] decision | Switch GHCR release workflow to short semver Docker tags

Updated `.github/workflows/release.yml` to trigger on `v*.*.*` git tags and
publish short semver Docker tags (`{{version}}` and `{{major}}.{{minor}}`, e.g.
`1.4.0` and `1.4` for `v1.4.0`) with `latest=false`, dropping `-alpine.*`,
`sha-*`, and the `sha256-<digest>` OCI referrer tag (`push-to-registry: false`
on `actions/attest-build-provenance`, keeping GitHub Attestations store and
BuildKit inline SBOM/provenance intact). Updated `README.md` examples.

## [2026-12-17] progress | Completed synology-csi-oss-ci and published v1.4.0-alpine.1

Added SHA-pinned `.github/workflows/ci.yml` and `.github/workflows/release.yml`,
updated `README.md` and `THREAT_MODEL.md`, verified green CI on `main`
(`f0c88cc`, run `50155042991`), and tagged/published initial release
`v1.4.0-alpine.1` (run `50155970757`) to
`ghcr.io/krystianmarek/synology-csi@sha256:8fdee575e359190a7d6c47c2d924f127d555f6e70d4061a56f770ad8edb4fc00`
(`v1.4.0-alpine.1`, `v1.4.0-alpine`, `sha-f0c88cc`; no `latest`). Verified
unauthenticated public pulls for `linux/amd64` and `linux/arm64`, container
runtime smoke checks, and `gh attestation verify` against `KrystianMarek`. See
[2026-12-17-synology-csi-oss-ci.md](plans/2026-12-17-synology-csi-oss-ci.md).

## [2026-12-17] progress | Implementation plan drafted for synology-csi-oss-ci

Added `github` remote (`git@github.com:KrystianMarek/synology-csi.git`),
verified public repository visibility and clean git history, claimed
`synology-csi-oss-ci`, and drafted
[2026-12-17-synology-csi-oss-ci.md](plans/2026-12-17-synology-csi-oss-ci.md).
Awaiting user approval before writing workflow files or publishing.

## [2026-12-17] progress | Completed synology-csi-oss-extract

Extracted and anonymized root `Dockerfile`, curated patch series
(`0001-iscsi-portal-host-and-blockdev.patch` with RFC 5737 test IPs and
`0002-hostexec-container-fallback.patch` with `hostexec_test.go` unit tests),
Apache-2.0 `NOTICE`, generic OSS `README.md`, and `THREAT_MODEL.md`.
Replaced starter Go template with `cmd/patchaudit` + `internal/patchaudit`
(`github.com/KrystianMarek/synology-csi`) and verified `go test -race`,
`factory-gate probe`, `R1`, isolated `R2`, multi-arch `docker buildx`,
and `pre-commit`. See
[2026-12-17-synology-csi-oss-extract.md](plans/2026-12-17-synology-csi-oss-extract.md).

## [2026-12-17] progress | Implementation plan drafted for synology-csi-oss-extract

Claimed `synology-csi-oss-extract` and drafted the implementation plan at
[doc/plans/2026-12-17-synology-csi-oss-extract.md](plans/2026-12-17-synology-csi-oss-extract.md)
after read-only inspection of the source build files and upstream
`SynologyOpenSource/synology-csi` `v1.4.0` (`02af05d973c19cf7b91802452afe7271bd6a7400`).
Awaiting user approval before starting implementation.

## [2026-12-17] progress | Repository initialized with ai-assisted-development and ai-assisted-engineering

Bootstrapped `synology-csi` from `ai-assisted-engineering` (`go` profile,
composed on pinned `ai-assisted-development`), initialized `pre-commit` + `bd`
Dolt tracking, and transferred epic `synology-csi-oss` with its three sequenced
tasks (`synology-csi-oss-extract`, `synology-csi-oss-ci`,
`synology-csi-oss-cutover`).
