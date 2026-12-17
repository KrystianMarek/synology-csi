# Overview

The synthesis front page of this wiki — the high-level idea, kept current as the
project evolves. Start here, then follow the links.

## What this is

`synology-csi` maintains a reproducible, multi-arch (`linux/amd64`, `linux/arm64`)
Alpine container build and minimal patch series on top of pinned upstream
`SynologyOpenSource/synology-csi` releases. It targets Kubernetes clusters
running mixed architectures or immutable host operating systems (such as Talos
Linux) with split management and iSCSI storage networks, and publishes public
OCI images to GHCR.

**Primary language / runtime:** Go (stdlib / upstream `synology-csi` patches), Docker/OCI (Alpine Linux)
**Package manager:** Go modules (`go.mod` / `go.sum`), `mise` (toolchain pinning), `pre-commit` (quality gates)

## The core idea

This project's `doc/` tree is maintained as a development-focused LLM Wiki — a
persistent, compounding, interlinked knowledge base that agents keep current.
See [AGENTS.md → Project as an LLM Wiki](../AGENTS.md#project-as-an-llm-wiki).

## Related

- [goals.md](goals.md) · [status.md](status.md) · [index.md](index.md)
- [../README.md](../README.md) · [../AGENTS.md](../AGENTS.md)
