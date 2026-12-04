---
title: Memory Optimization
weight: 4
---

tun2socks is designed for the best performance, so its memory consumption can sometimes be relatively high.

Starting with `v2.4.0`, there are three TCP options to tune it:

- `--tcp-sndbuf`: TCP send buffer size.
- `--tcp-rcvbuf`: TCP receive buffer size.
- `--tcp-auto-tuning`: TCP moderate receive buffer auto-tuning.

The default send and receive buffer size is 1 MiB, and receive buffer auto-tuning is disabled by default (it was enabled by default before `v2.4.0`).

To optimize memory usage on different systems, adjust the buffer sizes:

- If you have plenty of memory available, set a large buffer size, e.g. `2-4m`, and even turn on `--tcp-auto-tuning`. This uses a lot of RAM, but increases throughput.
- On memory-constrained systems, set a small buffer size, e.g. `16-64k`. A small buffer size can reduce memory usage by up to 80% compared to a large one.
