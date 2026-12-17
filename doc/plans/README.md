# Implementation Plans & Tasks

This directory contains implementation plans, feature roadmaps, and design documents.

> **Hard rule (from CLAUDE.md):** All implementation plans MUST be saved here **before implementation begins**. Agents must save the plan file and get user approval before writing any implementation code.

## Naming Convention

- `YYYY-MM-DD-<description>.md` for dated plans
- `<topic>.md` for ongoing tracking documents

## Plans Index

| Plan | Description | Status | Date |
|------|-------------|--------|------|
| [2026-12-17-synology-csi-oss-extract.md](2026-12-17-synology-csi-oss-extract.md) | Extract, generalize, and anonymize `synology-csi` patches, `Dockerfile`, unit tests, OSS docs, and `factory-gate` audit CLI (`synology-csi-oss-extract`) | Complete | 2026-12-17 |
| [2026-12-17-synology-csi-oss-ci.md](2026-12-17-synology-csi-oss-ci.md) | Set up GitHub Actions CI/CD, multi-arch GHCR publishing, SBOM/provenance attestations, and initial public release (`synology-csi-oss-ci`) | Complete | 2026-12-17 |

Status vocabulary: `Planning` → `Approved` → `Active` → `Complete` / `Superseded` / `Parked` / `Disabled`.

## Plan Template

```markdown
# Plan: <Title>

## Objective
What are we trying to achieve?

## Scope
What is included / excluded?

## Tasks
- [ ] Task 1
- [ ] Task 2
- [ ] Task 3

## Milestones
Target milestones (no time estimates — focus on what, not how long).

## Dependencies
Prerequisites and blockers.

## Success Criteria
How do we know this is done?
```

## Related

- Wiki hub: [Overview](../overview.md) · [Index](../index.md) · [Goals](../goals.md) · [Status](../status.md)
- [Operational Runbooks](../runbooks/README.md)
- [Inbox — Incoming Requests](../inbox/README.md)
- [Architecture Decisions](../decisions/README.md)
- [Vision & Ideas](../vision/README.md)
