# Status

Current progress snapshot — the narrative complement to `bd status`. Refresh on
any status change and during each [wiki-lint](runbooks/wiki-lint.md) pass. For
the live work queue, run `bd ready` and `bd status`.

_Last updated: 2026-12-17_

## In progress

- `synology-csi-oss-ci` claimed; implementation plan drafted at
  [2026-12-17-synology-csi-oss-ci.md](plans/2026-12-17-synology-csi-oss-ci.md)
  and awaiting user approval before writing workflow files or pushing to GitHub.

## Done recently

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
- Created dedicated repository and initialized `ai-assisted-development` +
  `ai-assisted-engineering` (Go profile) baseline with `pre-commit`, `bd`, and
  LLM Wiki scaffolding.

## Blocked / waiting

- `synology-csi-oss-cutover` (blocked by `synology-csi-oss-ci`)

## Next up

- Get user approval on
  [2026-12-17-synology-csi-oss-ci.md](plans/2026-12-17-synology-csi-oss-ci.md),
  then open `.worktrees/synology-csi-oss-ci` and implement.

## Related

- [goals.md](goals.md) · [log.md](log.md) · [index.md](index.md)
