---
title: Introduction
linkTitle: Documentation
toc: false
---

![tun2socks](/images/logo.png)

Welcome to the official documentation for [xjasonlyu/tun2socks](https://github.com/xjasonlyu/tun2socks).

tun2socks accepts incoming TCP/UDP packets through a TUN interface, and proxies them through a proxy server:

```text
TCP/UDP packets  <---(L3)--->  [TUN Device <-> User-space TCP/IP stack]  <---(L4)--->  [Proxy Server]
```

## Quickstart

Download a precompiled binary from [Releases](https://github.com/xjasonlyu/tun2socks/releases), then run:

```sh
tun2socks --device tun://tun0 --proxy socks5://1.2.3.4:1080
```

For detailed examples, see [Examples]({{< relref "/docs/getting-started/examples" >}}).

## Explore

{{< cards >}}
  {{< card link="getting-started" title="Getting Started" icon="play" subtitle="Install tun2socks and run it on your platform." >}}
  {{< card link="usage" title="Usage" icon="adjustments" subtitle="Proxy and device models, hooks and tuning options." >}}
  {{< card link="networking" title="Networking" icon="globe-alt" subtitle="Interfaces, routes and DNS for each operating system." >}}
  {{< card link="benchmarks" title="Benchmarks" icon="chart-bar" subtitle="Throughput compared with other tun2socks implementations." >}}
{{< /cards >}}

## License

This software is released under the [MIT](https://github.com/xjasonlyu/tun2socks/blob/main/LICENSE) open-source license.
