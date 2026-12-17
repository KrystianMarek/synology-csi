# synology-csi

Multi-arch (`linux/amd64` and `linux/arm64`) Alpine container build and curated
patch set for [`SynologyOpenSource/synology-csi`](https://github.com/SynologyOpenSource/synology-csi),
adding split control/data-plane iSCSI portal routing (`iscsiPortalHost`),
configurable `--blockdev-path`, and container-local `hostexec` fallback for
immutable Kubernetes operating systems (such as Talos Linux).

## Documentation & Workflow

- Agent instructions: [`AGENTS.md`](./AGENTS.md) and [`AGENTS.engineering.md`](./AGENTS.engineering.md)
- Project wiki: [`doc/overview.md`](./doc/overview.md) and [`doc/index.md`](./doc/index.md)
- Threat model: [`THREAT_MODEL.md`](./THREAT_MODEL.md)
