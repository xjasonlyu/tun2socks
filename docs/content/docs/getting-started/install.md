---
title: Installation
weight: 1
---

## Precompiled Binaries

Download the binary for your platform from [GitHub Releases](https://github.com/xjasonlyu/tun2socks/releases), extract it, and put it in a directory on your `PATH`.

{{< tabs >}}
  {{< tab name="Linux / macOS / BSD" >}}
  Replace `<os>-<arch>` with your platform, e.g. `linux-amd64`, `darwin-arm64` or `freebsd-amd64`:

  ```sh
  unzip tun2socks-<os>-<arch>.zip
  sudo install tun2socks-<os>-<arch> /usr/local/bin/tun2socks
  ```
  {{< /tab >}}
  {{< tab name="Windows" >}}
  tun2socks uses [Wintun](https://www.wintun.net/) to create the TUN device on Windows. Download it, and put `wintun.dll` for your architecture next to `tun2socks.exe` or in a directory on your `PATH`.
  {{< /tab >}}
{{< /tabs >}}

{{< callout type="info" >}}
Creating a TUN device needs root privileges on Linux, macOS and BSD, and administrator privileges on Windows.
{{< /callout >}}

## Docker

Images are published to [Docker Hub](https://hub.docker.com/r/xjasonlyu/tun2socks) and [GitHub Container Registry](https://github.com/xjasonlyu/tun2socks/pkgs/container/tun2socks):

```sh
docker pull ghcr.io/xjasonlyu/tun2socks:latest
```

See [Docker]({{< relref "docker" >}}) for how to run it.

## Install from Source

You need [Go](https://go.dev/dl/), at the version required by [`go.mod`](https://github.com/xjasonlyu/tun2socks/blob/main/go.mod).

### With `go install`

```sh
go install github.com/xjasonlyu/tun2socks/v2@latest
```

### With `make`

Building with `make` also needs git and make. It embeds the version and commit into the binary.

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

To build for all supported platforms and architectures instead, run `make all-arch`. The binaries are written to `./build`.

## Verify

```sh
tun2socks --version
```
