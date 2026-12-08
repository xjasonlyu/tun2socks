---
title: Memory Optimization
weight: 5
---

tun2socks is tuned for throughput by default, which can use a lot of memory when there are many connections. The memory used by each TCP connection is mostly its send and receive buffers, which you can tune with these options:

| Option | Default | Description |
| --- | --- | --- |
| `--tcp-sndbuf` | `1m` | TCP send buffer size. |
| `--tcp-rcvbuf` | `1m` | TCP receive buffer size. |
| `--tcp-auto-tuning` | disabled | TCP receive buffer auto-tuning, which grows the receive buffer as needed. |

Sizes accept units such as `64k`, `512KiB` or `2m`, and are limited to the range `4k`–`4m`.

Choose the buffer size based on the memory available:

- **Plenty of memory:** set a large buffer size, e.g. `2m`–`4m`, and enable `--tcp-auto-tuning`. This uses more memory, but increases throughput.
- **Limited memory:** set a small buffer size, e.g. `16k`–`64k`. This can use up to 80% less memory than a large buffer size, at the cost of throughput.

For example, on a router with little memory:

```sh
tun2socks --device tun0 --proxy socks5://host:port --tcp-sndbuf 32k --tcp-rcvbuf 32k
```

{{< callout type="info" >}}
Before `v2.4.0`, receive buffer auto-tuning was enabled by default.
{{< /callout >}}
