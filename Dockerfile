FROM --platform=$BUILDPLATFORM golang:alpine AS builder

RUN apk add --no-cache make git

WORKDIR /src
COPY . /src

ARG TARGETOS TARGETARCH TARGETVARIANT
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    make tun2socks

FROM alpine:latest

COPY docker/entrypoint.sh /entrypoint.sh
COPY --from=builder /src/build/tun2socks /usr/bin/tun2socks

RUN set -eux; \
    apk add --no-cache \
        iproute2 \
        iptables \
        tzdata \
    ; \
    chmod +x /entrypoint.sh

# set up a symlink farm to switch to legacy iptables via PATH
RUN set -eux; \
    apk add --no-cache iptables-legacy; \
    mkdir -p /usr/local/sbin/.iptables-legacy; \
    for f in \
        iptables \
        iptables-save \
        iptables-restore \
        ip6tables \
        ip6tables-save \
        ip6tables-restore \
    ; do \
        b="$(command -v "${f/tables/tables-legacy}")"; \
        "$b" --version; \
        ln -svT "$b" "/usr/local/sbin/.iptables-legacy/$f"; \
    done; \
    export PATH="/usr/local/sbin/.iptables-legacy:$PATH"; \
    iptables --version | grep legacy

ENV TUN=tun0
ENV ADDR=198.18.0.1/15
ENV LOGLEVEL=info
ENV PROXY=direct://
ENV MTU=9000
ENV RESTAPI=
ENV UDP_TIMEOUT=
ENV TCP_SNDBUF=
ENV TCP_RCVBUF=
ENV TCP_AUTO_TUNING=
ENV MULTICAST_GROUPS=
ENV EXTRA_COMMANDS=
ENV TUN_INCLUDED_ROUTES=
ENV TUN_EXCLUDED_ROUTES=
ENV IPTABLES_LEGACY=

ENTRYPOINT ["/entrypoint.sh"]
