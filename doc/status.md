# Status

Current progress snapshot — the narrative complement to `bd status`. Refresh on
any status change and during each [wiki-lint](runbooks/wiki-lint.md) pass. For
the live work queue, run `bd ready` and `bd status`.

_Last updated: 2026-12-17_

## In progress

- Repository bootstrap complete; ready to begin `synology-csi-oss-extract`.

## Done recently

- Created dedicated repository and initialized `ai-assisted-development` +
  `ai-assisted-engineering` (Go profile) baseline with `pre-commit`, `bd`, and
  LLM Wiki scaffolding.
- Transferred `synology-csi-oss` epic and child tasks into this repository's
  `bd` database.

## Blocked / waiting

- `synology-csi-oss-ci` (blocked by `synology-csi-oss-extract`)
- `synology-csi-oss-cutover` (blocked by `synology-csi-oss-ci`)

## Next up

- Claim `synology-csi-oss-extract` and write an implementation plan under
  `doc/plans/`.

## Related

- [goals.md](goals.md) · [log.md](log.md) · [index.md](index.md)
