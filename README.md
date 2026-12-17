# synology-csi

Reproducible multi-arch (`linux/amd64` and `linux/arm64`) Alpine container build
and curated patch series on top of pinned upstream
[`SynologyOpenSource/synology-csi`](https://github.com/SynologyOpenSource/synology-csi)
`v1.4.0` (commit `02af05d973c19cf7b91802452afe7271bd6a7400`).

## Why This Build Exists

1. **Multi-arch Alpine runtime without RHEL entitlements:** Upstream `v1.4.0`
   switched its base image to Red Hat UBI9 (which requires a RHEL subscription
   for `e2fsprogs`, `xfsprogs`, `nfs-utils`, and `cifs-utils`), dropped
   `btrfs-progs`, and did not publish official `v1.4.0` or `linux/arm64` images.
   This image builds on pinned `alpine:3.21` for both `linux/amd64` and
   `linux/arm64` and includes `btrfs-progs`, `e2fsprogs`, `xfsprogs`,
   `util-linux`, `iproute2`, `nfs-utils`, `cifs-utils`, and `nvme-cli`.
2. **Split management and iSCSI data networks (`iscsiPortalHost`):**
   [`patches/0001-iscsi-portal-host-and-blockdev.patch`](patches/0001-iscsi-portal-host-and-blockdev.patch)
   adds an optional `iscsiPortalHost` field to `client-info.yml`. DSM HTTPS
   control-plane API calls stay on `host`, while iSCSI portal discovery, login,
   and logout target `iscsiPortalHost` (falling back to `host` when unset).
3. **Immutable Kubernetes OS support (`--blockdev-path` + `local:` `hostexec` fallback):**
   - [`patches/0001-iscsi-portal-host-and-blockdev.patch`](patches/0001-iscsi-portal-host-and-blockdev.patch)
     exposes `--blockdev-path` and wires it into `hostexec` so `blockdev` can be
     configured explicitly on nodes where `/host/usr/bin/env` does not exist
     (such as Talos Linux).
   - [`patches/0002-hostexec-container-fallback.patch`](patches/0002-hostexec-container-fallback.patch)
     teaches `pkg/utils/hostexec` to recognize a `local:` command prefix (for
     example `--blockdev-path=local:/sbin/blockdev`). Prefixed commands strip
     `local:` and run directly inside the Alpine container without `chroot` or
     host `/usr/bin/env`.

## Published Container Images (GHCR)

Multi-arch images (`linux/amd64` and `linux/arm64`) with embedded SPDX SBOMs
and SLSA build provenance attestations are published to GitHub Container
Registry on every release tag:

```bash
# Pull by short semver tag (e.g. 1.4.0 or 1.4 from git tag v1.4.0)
docker pull ghcr.io/krystianmarek/synology-csi:1.4.0

# Prefer immutable digest pinning in Kubernetes manifests
# image: ghcr.io/krystianmarek/synology-csi:1.4.0@sha256:<digest>

# Verify GitHub build provenance attestation
gh attestation verify oci://ghcr.io/krystianmarek/synology-csi:1.4.0 \
  --owner KrystianMarek
```

## Configuration Examples

### Split Control / Data Plane (`client-info.yml`)

Use `host` for the DSM management endpoint and `iscsiPortalHost` for the
dedicated storage-network iSCSI portal (RFC 5737 documentation IPs shown):

```yaml
clients:
  - host: 192.0.2.10
    port: 5001
    https: true
    username: csi-user
    password: "<secret>"
    iscsiPortalHost: 198.51.100.20
```

When `iscsiPortalHost` is omitted, the driver preserves upstream behavior and
uses `host` for iSCSI portals.

### Immutable Host OS (Talos Linux) Node Flags

On Talos Linux (with the `iscsi-tools` and `util-linux-tools` system
extensions), pass explicit paths for host binaries and use the `local:` prefix
for utilities bundled inside the Alpine container image:

```yaml
args:
  - --nodeid=$(KUBE_NODE_NAME)
  - --endpoint=$(CSI_ENDPOINT)
  - --client-info=/etc/synology/client-info.yml
  - --chroot-dir=/host
  - --iscsiadm-path=/usr/local/sbin/iscsiadm
  - --blockdev-path=local:/sbin/blockdev
```

## Building & Verifying Locally

Build a multi-arch image locally with Docker Buildx:

```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t synology-csi:local \
  .
```

Run the repository's patch-integrity and anonymization audit suite:

```bash
mise run build
./dist/synology-csi-audit --root .
mise run test
mise run lint
mise run probe
mise run verify
```

## Upstream Attribution & License

- This repository is licensed under the **Apache License, Version 2.0**
  ([`LICENSE`](LICENSE)), matching upstream
  [`SynologyOpenSource/synology-csi`](https://github.com/SynologyOpenSource/synology-csi)
  (`Copyright 2021 Synology Inc.`).
- See [`NOTICE`](NOTICE) for full upstream attribution and a summary of the
  modifications carried in [`patches/`](patches/) and [`Dockerfile`](Dockerfile).
- Both `LICENSE` and `NOTICE` are copied into `/licenses/` inside every built
  container image.

## Documentation & Governance

- Project wiki: [`doc/overview.md`](doc/overview.md) and [`doc/index.md`](doc/index.md)
- Threat model: [`THREAT_MODEL.md`](THREAT_MODEL.md)
- Agent & engineering rules: [`AGENTS.md`](AGENTS.md) and [`AGENTS.engineering.md`](AGENTS.engineering.md)
