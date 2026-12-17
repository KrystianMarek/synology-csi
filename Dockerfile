# Multi-arch (linux/amd64 + linux/arm64) Alpine build of SynologyOpenSource/synology-csi v1.4.0
# with curated patches (iscsiPortalHost split control/data plane, --blockdev-path,
# and container-local hostexec fallback).

FROM --platform=$BUILDPLATFORM golang:1.21.13-alpine AS builder

RUN apk add --no-cache git make patch

ARG UPSTREAM_REF=02af05d973c19cf7b91802452afe7271bd6a7400
WORKDIR /src
RUN git init . \
    && git remote add origin https://github.com/SynologyOpenSource/synology-csi.git \
    && git fetch --depth 1 origin "${UPSTREAM_REF}" \
    && git checkout FETCH_HEAD

COPY patches/ /patches/
RUN for p in /patches/*.patch; do git apply "$p"; done

RUN go test -v ./pkg/...

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    go build -v -ldflags='-s -w -extldflags "-static"' -o /out/synology-csi-driver ./

FROM alpine:3.21

LABEL org.opencontainers.image.title="synology-csi" \
      org.opencontainers.image.description="Multi-arch Alpine build of SynologyOpenSource/synology-csi with split iSCSI portal routing and container-local hostexec fallback." \
      org.opencontainers.image.source="https://github.com/KrystianMarek/synology-csi" \
      org.opencontainers.image.licenses="Apache-2.0"

RUN apk add --no-cache \
        bash \
        btrfs-progs \
        ca-certificates \
        cifs-utils \
        coreutils \
        e2fsprogs \
        e2fsprogs-extra \
        iproute2 \
        nfs-utils \
        nvme-cli \
        util-linux \
        xfsprogs \
        xfsprogs-extra \
    && test -x /usr/sbin/chroot || ln -sf /usr/bin/chroot /usr/sbin/chroot

COPY LICENSE /licenses/LICENSE
COPY NOTICE /licenses/NOTICE
COPY --from=builder /out/synology-csi-driver /synology-csi-driver

USER 1000
ENTRYPOINT ["/synology-csi-driver"]
