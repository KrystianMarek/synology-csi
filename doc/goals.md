# Goals

Long-horizon (north star) and short-horizon (current cycle) goals. When a goal
is met, move it to "Achieved"; when direction changes, revise it and note the
change in [log.md](log.md).

## North star (long horizon)

- Maintain a clean, anonymized, upstream-compatible multi-arch (`linux/amd64` +
  `linux/arm64`) `synology-csi` container image published publicly on GHCR with
  automated CI verification and provenance attestations.

## Current cycle (short horizon)

- [ ] Complete epic `synology-csi-oss`:
  - [x] `synology-csi-oss-extract` — Extract, generalize, and anonymize
        patches, `Dockerfile`, unit tests, license/attribution, and README.
  - [x] `synology-csi-oss-ci` — Set up CI/CD and multi-arch GHCR release
        publishing with SBOM/provenance attestations (`v1.4.0-alpine.1`).
  - [ ] `synology-csi-oss-cutover` — Cut over downstream cluster manifests to
        the digest-pinned GHCR image and retire the legacy in-tree build.

## Achieved

- _nothing yet_

## Related

- [overview.md](overview.md) · [status.md](status.md)
- [vision/](vision/README.md) · [plans/](plans/README.md)
