---
title: Benchmarks
weight: 4
---

{{< callout type="info" >}}
These results were measured with tun2socks `v2.3.2`, `badvpn-tun2socks 1.999.130` and `go-tun2socks v1.16.11`.
{{< /callout >}}

## Setup

The host connects to the iPerf3 server with a 10G network card.

### Platform A (Host)

A Docker container.

- **OS**: Arch Linux
- **CPU**: Intel(R) Core(TM) i5-10500 CPU @ 3.10GHz
- **Interfaces**:
  - eth0: 172.17.0.3

```text
eth0: flags=4163<UP,BROADCAST,RUNNING,MULTICAST>  mtu 1500
        inet 172.17.0.3  netmask 255.255.0.0  broadcast 172.17.255.255
        ether 02:42:ac:11:00:03  txqueuelen 0  (Ethernet)
        RX packets 862435  bytes 112455267 (107.2 MiB)
        RX errors 0  dropped 0  overruns 0  frame 0
        TX packets 1215554  bytes 11083124435 (10.3 GiB)
        TX errors 0  dropped 0 overruns 0  carrier 0  collisions 0
```

### Platform B (iPerf3 Server)

A physical machine.

- **OS**: Synology Linux
- **CPU**: Intel(R) Atom(TM) CPU C3538 @ 2.10GHz
- **Servers**:
  - SOCKS5 server listens on: `0.0.0.0:1080`
  - iPerf3 server listens on: `0.0.0.0:5201`
- **Interfaces**:
  - ovs_eth4: 192.168.0.1
  - ovs_eth5: 192.168.1.1

```text
ovs_eth4  Link encap:Ethernet  HWaddr 6C:92:BF:32:4C:2E  
          inet addr:192.168.0.1  Bcast:192.168.0.7  Mask:255.255.255.248
          UP BROADCAST RUNNING MULTICAST  MTU:9000  Metric:1
          RX packets:1549731 errors:0 dropped:0 overruns:0 frame:0
          TX packets:747607 errors:0 dropped:0 overruns:0 carrier:0
          collisions:0 txqueuelen:1 
          RX bytes:56500520306 (52.6 GiB)  TX bytes:274417116 (261.7 MiB)

ovs_eth5  Link encap:Ethernet  HWaddr 6C:92:BF:32:4C:2F  
          inet addr:192.168.1.1  Bcast:192.168.1.7  Mask:255.255.255.248
          UP BROADCAST RUNNING MULTICAST  MTU:9000  Metric:1
          RX packets:21290414 errors:0 dropped:0 overruns:0 frame:0
          TX packets:12056862 errors:0 dropped:0 overruns:0 carrier:0
          collisions:0 txqueuelen:1 
          RX bytes:240109208206 (223.6 GiB)  TX bytes:8133459597 (7.5 GiB)
```

## Pre-configuration

Create a TUN interface on the host:

- Name: tun0
- IP: 198.18.0.1
- MTU: 9000

Then route the iPerf server through it: `ip route add 192.168.1.1 dev tun0`.

```text
tun0: flags=4305<UP,POINTOPOINT,RUNNING,NOARP,MULTICAST>  mtu 9000
        inet 198.18.0.1  netmask 255.254.0.0  destination 198.18.0.1
        unspec 00-00-00-00-00-00-00-00-00-00-00-00-00-00-00-00  txqueuelen 500  (UNSPEC)
        RX packets 1290355  bytes 63071148 (60.1 MiB)
        RX errors 0  dropped 0  overruns 0  frame 0
        TX packets 2059447  bytes 11076291809 (10.3 GiB)
        TX errors 0  dropped 14 overruns 0  carrier 0  collisions 0
```

## Benchmark

{{< callout type="info" >}}
Upload and download speeds were tested with different numbers of connections, and each test was run multiple times to get an average result.
{{< /callout >}}

### Raw Speed

First, test the raw connection speed from the host to the server with iPerf3, without tun2socks. Download reaches more than 9 Gbits/sec, as expected.

Upload
```console
$ iperf3 -c 192.168.0.1
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec  7.30 GBytes  6.27 Gbits/sec    9             sender
[  5]   0.00-10.00  sec  7.29 GBytes  6.26 Gbits/sec                  receiver

$ iperf3 -c 192.168.0.1 -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec  7.97 GBytes  6.84 Gbits/sec  6453             sender
[SUM]   0.00-10.00  sec  7.91 GBytes  6.79 Gbits/sec                  receiver
```

Download
```console
$ iperf3 -c 192.168.0.1 -R
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec  10.9 GBytes  9.41 Gbits/sec   11             sender
[  5]   0.00-10.00  sec  10.9 GBytes  9.40 Gbits/sec                  receiver

$ iperf3 -c 192.168.0.1 -R -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec  11.0 GBytes  9.42 Gbits/sec  167             sender
[SUM]   0.00-10.00  sec  11.0 GBytes  9.41 Gbits/sec                  receiver
```

### badvpn-tun2socks

[badvpn-tun2socks](https://github.com/ambrop72/badvpn), installed with `pacman` on Arch Linux.

- Version: `BadVPN tun2socks 1.999.130`
- Command Line: `badvpn-tun2socks --tundev tun0 --socks-server-addr 192.168.0.1:1080 --netif-ipaddr 198.18.0.1 --netif-netmask 255.255.254.0`

Upload
```console
$ iperf3 -c 192.168.1.1   
- - - - - - - - - - - - - - - - - - - - - - - - -
[ ID] Interval           Transfer     Bitrate         Retr
[  5]   0.00-10.00  sec   803 MBytes   674 Mbits/sec    0             sender
[  5]   0.00-10.00  sec   802 MBytes   673 Mbits/sec                  receiver

$ iperf3 -c 192.168.1.1 -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec   944 MBytes   792 Mbits/sec   10             sender
[SUM]   0.00-10.00  sec   939 MBytes   788 Mbits/sec                  receiver
```

Download
```console
$ iperf3 -c 192.168.1.1 -R               
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec  3.35 GBytes  2.88 Gbits/sec    0             sender
[  5]   0.00-10.00  sec  3.34 GBytes  2.87 Gbits/sec                  receiver

$ iperf3 -c 192.168.1.1 -R -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec  3.45 GBytes  2.96 Gbits/sec    1             sender
[SUM]   0.00-10.00  sec  3.34 GBytes  2.87 Gbits/sec                  receiver
```

### go-tun2socks

[go-tun2socks](https://github.com/eycorsican/go-tun2socks), downloaded from its GitHub releases.

- Version: `v1.16.11`
- Command Line: `tun2socks-linux-amd64 -proxyServer 192.168.0.1:1080 -tunName tun0 -tunPersist`

Upload
```console
$ iperf3 -c 192.168.1.1   
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec   394 MBytes   331 Mbits/sec    0             sender
[  5]   0.00-10.00  sec   393 MBytes   329 Mbits/sec                  receiver

$ iperf3 -c 192.168.1.1 -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec   399 MBytes   335 Mbits/sec   10             sender
[SUM]   0.00-10.01  sec   392 MBytes   329 Mbits/sec                  receiver
```

Download
```console
$ iperf3 -c 192.168.1.1 -R
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec  2.62 GBytes  2.25 Gbits/sec    0             sender
[  5]   0.00-10.00  sec  2.61 GBytes  2.24 Gbits/sec                  receiver

$ iperf3 -c 192.168.1.1 -R -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec  3.00 GBytes  2.58 Gbits/sec   14             sender
[SUM]   0.00-10.00  sec  2.91 GBytes  2.50 Gbits/sec                  receiver
```

### tun2socks

This project.

- Version: `v2.3.2`
- Command Line: `tun2socks-linux-amd64 -device tun0 -proxy socks5://192.168.0.1:1080`

Upload
```console
$ iperf3 -c 192.168.1.1   
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec  3.40 GBytes  2.92 Gbits/sec  951             sender
[  5]   0.00-10.00  sec  3.38 GBytes  2.91 Gbits/sec                  receiver

$ iperf3 -c 192.168.1.1 -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec  5.55 GBytes  4.76 Gbits/sec   84             sender
[SUM]   0.00-10.02  sec  5.53 GBytes  4.74 Gbits/sec                  receiver
```

Download
```console
$ iperf3 -c 192.168.1.1 -R
- - - - - - - - - - - - - - - - - - - - - - - - -
[  5]   0.00-10.00  sec  3.53 GBytes  3.03 Gbits/sec    0             sender
[  5]   0.00-10.00  sec  3.51 GBytes  3.02 Gbits/sec                  receiver

$ iperf3 -c 192.168.1.1 -R -P 10
- - - - - - - - - - - - - - - - - - - - - - - - -
[SUM]   0.00-10.00  sec  8.60 GBytes  7.38 Gbits/sec    1             sender
[SUM]   0.00-10.00  sec  8.51 GBytes  7.31 Gbits/sec                  receiver
```

## Summary

tun2socks performs best in every scenario. With 10 parallel connections, it reaches:

- 70% of the raw upload speed
- 78% of the raw download speed

![benchmark](/images/benchmark.png)
