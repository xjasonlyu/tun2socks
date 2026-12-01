FROM --platform=$BUILDPLATFORM golang:alpine AS builder

RUN apk add --update --no-cache make git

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

RUN apk add --update --no-cache iptables iptables-legacy iproute2 tzdata \
    && mkdir -p /usr/lib/iptables-legacy \
    && for cmd in iptables ip6tables; do \
         for suffix in "" -save -restore; do \
           ln -s "$(command -v "$cmd-legacy$suffix")" "/usr/lib/iptables-legacy/$cmd$suffix" || exit 1; \
         done; \
       done \
    && PATH="/usr/lib/iptables-legacy:$PATH" iptables -V | grep -q legacy \
    && chmod +x /entrypoint.sh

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
