# Threat Model — synology-csi

## System Boundary

This repository produces two artifacts:

1. **Container image (`Dockerfile` + `patches/`):** Fetches pinned upstream
   [`SynologyOpenSource/synology-csi`](https://github.com/SynologyOpenSource/synology-csi)
   source by immutable 40-character Git commit SHA, applies audited local
   unified diffs, executes upstream and patch unit tests, and packages a static
   CSI driver binary into a pinned Alpine Linux runtime image.
2. **Repository audit CLI (`cmd/patchaudit`, `internal/patchaudit`):** Offline,
   stdlib-only Go CLI (`dist/synology-csi-audit`) that parses `Dockerfile`,
   `patches/*.patch`, and top-level public docs to enforce commit pinning,
   unified diff integrity, and public open-source anonymization hygiene.

Neither build nor local verification requires ambient cloud, NAS, or cluster
credentials.

## Trust Zones & Threats (STRIDE)

| Threat | Surface | Mitigation | Verification Gate |
|---|---|---|---|
| **Tampering / Upstream Drift** | Floating upstream Git tag or unpinned Alpine runtime base image | `Dockerfile` pins `UPSTREAM_REF` to a full 40-character Git commit SHA and pins `alpine:<major>.<minor>`; `patchaudit` rejects unpinned refs or floating `latest` base tags | `acceptance_tests`, `contract_tests`, `unit_tests` |
| **Patch Corruption / Silent Misapplication** | Malformed hunk headers or line counts in `patches/*.patch` | `patchaudit` verifies strict unified diff headers and per-hunk old/new line counts; `Dockerfile` applies patches with strict `git apply` (no `--ignore-whitespace`) and runs `go test -v ./pkg/...` | `component_tests`, `fuzz_tests`, `docker build` |
| **Information Disclosure (Public OSS Leakage)** | Accidental commit of RFC 1918 site IPs, private domains, or secrets in patches, Dockerfile, or docs | `patchaudit` rejects RFC 1918 IPv4 literals and `.local`/`.lan`/`.internal`/`.home.arpa` hostnames while allowing RFC 5737 documentation IPs; `factory-gate` runs static secret scanning | `unit_tests`, `regression_tests`, `secret_scanning`, `config_tests` |
| **Elevation of Privilege (`hostexec` Boundary)** | Container-local `local:` prefix vs host `chroot` command execution in privileged CSI node DaemonSets | `local:` prefix only triggers when explicitly configured via operator CLI flags (e.g. `--blockdev-path=local:/sbin/blockdev`); non-prefixed commands remain wrapped in `env` + `chroot`; controller pods run as `USER 1000` | `pkg/utils/hostexec` unit tests, `agent_identity_least_privilege`, `hostile_code_isolation` |
| **Supply Chain & Vacuous Gates** | Go module drift, compromised GitHub Actions, or empty test suites passing CI | Stdlib-only `go.mod` / `go.sum` verified with `-mod=readonly`, CycloneDX SBOM bound to `dist/synology-csi-audit`, isolated seeded-defect falsifiability probe (`PASS -> FAIL -> PASS`), all GitHub Actions pinned to 40-char commit SHAs, least-privilege OIDC `GITHUB_TOKEN` publishing to GHCR with BuildKit SPDX SBOM + SLSA provenance + `actions/attest-build-provenance` | `dependency_vulnerability_policy`, `license_sbom_provenance`, `gate_falsification`, `.github/workflows/ci.yml`, `.github/workflows/release.yml` |

## Residual Risk & Review Cadence

- The CSI node DaemonSet runs privileged on Kubernetes worker nodes (`runAsUser: 0`,
  host mount namespace) because iSCSI login and filesystem mounts require host
  kernel privileges. Operators must treat CSI node DaemonSet arguments and
  `client-info.yml` Secrets as cluster-admin-equivalent assets.
- Update this threat model whenever adding new patches, upstream base bumps,
  runtime packages, or external network/credential boundaries.
