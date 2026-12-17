# Wiki Log

Append-only chronological record of wiki activity. **Newest entries at the top.**

Each entry starts with a consistent prefix so the log is greppable:

```
## [YYYY-MM-DD] <type> | <title>
```

Types: `ingest`, `decision`, `progress`, `lint`.
Timeline: `grep "^## \[" doc/log.md | head`.

---

## [2026-12-17] progress | Repository initialized with ai-assisted-development and ai-assisted-engineering

Bootstrapped `synology-csi` from `ai-assisted-engineering` (`go` profile,
composed on pinned `ai-assisted-development`), initialized `pre-commit` + `bd`
Dolt tracking, and transferred epic `synology-csi-oss` with its three sequenced
tasks (`synology-csi-oss-extract`, `synology-csi-oss-ci`,
`synology-csi-oss-cutover`).
