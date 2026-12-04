---
title: Docker Compose
weight: 3
---

{{< callout type="info" >}}
Use Compose file format version 2, since version 3 doesn't let you specify network gateways.
{{< /callout >}}

## Example

`docker-compose.yml`:

```yaml
version: '2.4'

services:
  tun2socks:
    image: ghcr.io/xjasonlyu/tun2socks:latest
    mem_limit: 1000000000
    memswap_limit: 2000000000
    mem_reservation: 512m
    cap_add:
      - NET_ADMIN
    devices:
        - '/dev/net/tun:/dev/net/tun'
    environment:
      - LOGLEVEL=info             # default
      - TUN=tun0                  # default
      - ADDR=198.18.0.1/15        # default
      - MTU=9000                  # default
      - PROXY=socks5://host:port  # default: direct://
      - RESTAPI=                  # optional
      - TCP_SNDBUF=               # optional
      - TCP_RCVBUF=               # optional
      - TCP_AUTO_TUNING=          # optional
      - UDP_TIMEOUT=              # optional
      - MULTICAST_GROUPS=         # optional
      - EXTRA_COMMANDS=           # optional
      - TUN_INCLUDED_ROUTES=      # optional
      - TUN_EXCLUDED_ROUTES=      # optional
      - IPTABLES_LEGACY=          # optional
      # - GODEBUG=madvdontneed=1  # optional
    networks:
      switch:
        ipv4_address: 172.20.1.2
    sysctls:
      - net.ipv4.ip_forward=1
      # - net.ipv4.conf.all.rp_filter=0
    restart: unless-stopped
    container_name: tun2socks

networks:
  switch:
    name: switch
    ipam:
      driver: default
      config:
        - subnet: '172.20.1.0/25'
          gateway: 172.20.1.1
    driver: macvlan
    driver_opts:
      parent: eth0
```

## Environment Variables

The container creates the TUN device, sets up policy routing and starts tun2socks based on these variables:

| Variable | Default | Description |
| --- | --- | --- |
| `LOGLEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` or `silent`. |
| `TUN` | `tun0` | Name of the TUN device. |
| `ADDR` | `198.18.0.1/15` | Address assigned to the TUN device. |
| `MTU` | `9000` | MTU of the TUN device. |
| `PROXY` | `direct://` | Proxy to use, see [Proxy Models]({{< relref "/docs/usage/proxy-models" >}}). |
| `RESTAPI` | | Listen address of the REST API, e.g. `:8080`. |
| `TCP_SNDBUF` | | TCP send buffer size, see [Memory Optimization]({{< relref "/docs/usage/memory-optimization" >}}). |
| `TCP_RCVBUF` | | TCP receive buffer size. |
| `TCP_AUTO_TUNING` | | Set to `1` to enable TCP receive buffer auto-tuning. |
| `UDP_TIMEOUT` | | Timeout for each UDP session, e.g. `60s`. |
| `MULTICAST_GROUPS` | | Multicast groups, separated by commas. |
| `EXTRA_COMMANDS` | | Shell commands to run before tun2socks starts. |
| `TUN_INCLUDED_ROUTES` | | Destinations routed through the TUN device, separated by commas. |
| `TUN_EXCLUDED_ROUTES` | | Destinations that bypass the TUN device, separated by commas. |
| `IPTABLES_LEGACY` | | Set to `1` to use the `iptables-legacy` backend in `EXTRA_COMMANDS`. |
| `FWMARK` | `0x22b` | Firewall mark set on tun2socks' outgoing traffic. |
| `TABLE` | `0x22b` | Routing table used for traffic sent to the TUN device. |
| `CLONE_MAIN` | `1` | Set to `0` to not copy the main routing table into `TABLE`. |

## Start

```sh
docker-compose up -d
```
