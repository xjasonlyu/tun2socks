---
title: Installation
weight: 1
---

## Precompiled Binaries

Download a precompiled binary for your platform from [GitHub Releases](https://github.com/xjasonlyu/tun2socks/releases).

## Docker

Docker images are published to [Docker Hub](https://hub.docker.com/r/xjasonlyu/tun2socks) and [GitHub Container Registry](https://github.com/xjasonlyu/tun2socks/pkgs/container/tun2socks):

```sh
docker pull ghcr.io/xjasonlyu/tun2socks:latest
```

See [Docker Compose]({{< relref "docker-compose" >}}) for a complete setup.

## Install from Source

### Dependencies

Make sure the following dependencies are installed:

- [Go](https://go.dev/dl/), the version required by [`go.mod`](https://github.com/xjasonlyu/tun2socks/blob/main/go.mod)
- git
- make

### Install

Simply use `go install`:

```sh
go install github.com/xjasonlyu/tun2socks/v2@latest
```

### Build

{{% steps %}}

### Clone the source code

```sh
git clone https://github.com/xjasonlyu/tun2socks.git
cd tun2socks
```

### Build and install the binary

```sh
make tun2socks
sudo cp ./build/tun2socks /usr/local/bin
```

{{% /steps %}}

Or build for all architectures:

```sh
make all-arch
```
